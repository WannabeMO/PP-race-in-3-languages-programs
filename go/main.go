package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"race/account"
)

const threads, amount = 100, 10

// variants are the versions of the account that can be run.
var variants = []string{"unsafe", "barrier", "mutex", "actor"}

func main() {
	variant := flag.String("variant", "unsafe", strings.Join(variants, " | "))
	runs := flag.Int("runs", 1, "how many times to run the experiment; more than 1 is a stress run")
	flag.Parse()

	if !slices.Contains(variants, *variant) {
		fail("unknown variant %q (want %s)", *variant, strings.Join(variants, ", "))
	}
	if *runs < 1 {
		fail("-runs must be at least 1, got %d", *runs)
	}

	// Run the experiment the given number of times, each time on a fresh
	// account, and add up what every run measured.
	var (
		goroutines   int           // goroutines per run
		balance      int           // the balance after the last run
		lost         int           // deposits lost over all runs
		runsWithLoss int           // runs that lost at least one deposit
		mostLost     int           // the most deposits lost in a single run
		total        time.Duration // the time of all runs together
	)
	for range *runs {
		r := run(*variant)

		goroutines = r.goroutines
		balance = r.balance
		lost += r.lost
		if r.lost > 0 {
			runsWithLoss++
		}
		mostLost = max(mostLost, r.lost)
		total += r.elapsed
	}

	deposits := *runs * goroutines
	line("variant", "%s", *variant)
	line("runs", "%d", *runs)
	line("goroutines", "%d per run", goroutines)
	line("deposit", "%d kr. each", amount)
	line("expected", "%d kr. per run", goroutines*amount)
	if *runs == 1 {
		// Over many runs the balance differs from run to run, so it is
		// only shown for a single run.
		line("balance", "%d kr.", balance)
	}
	line("lost", "%d of %d deposits (%.2f%%)", lost, deposits, percent(lost, deposits))
	line("runs with loss", "%d of %d (%.1f%%)", runsWithLoss, *runs, percent(runsWithLoss, *runs))
	line("most lost", "%d in one run", mostLost)
	line("time", "%.3f ms per run on average, %.3f ms in total",
		ms(total)/float64(*runs), ms(total))
}

// result is what one run of the experiment measured.
type result struct {
	goroutines int           // how many goroutines deposited
	balance    int           // the balance afterwards
	lost       int           // deposits missing from the balance afterwards
	elapsed    time.Duration // from starting the goroutines until all had finished
}

// run does the experiment once, on a fresh account: every goroutine deposits
// amount at the same moment, and the result says how many deposits were lost.
func run(variant string) result {
	acc, goroutines, done := newAccount(variant)
	// done runs when run returns, after Balance below has been read
	// (for the actor, done is Close, and Balance after Close would panic).
	defer done()

	start := make(chan struct{}) // start gate: release every goroutine at once
	var wg sync.WaitGroup
	t0 := time.Now()
	for range goroutines {
		wg.Go(func() {
			<-start
			acc.Deposit(amount)
		})
	}
	close(start)
	wg.Wait()
	elapsed := time.Since(t0)

	balance := acc.Balance()
	return result{
		goroutines: goroutines,
		balance:    balance,
		lost:       (goroutines*amount - balance) / amount,
		elapsed:    elapsed,
	}
}

// newAccount returns a fresh account of the given variant, how many
// goroutines deposit into it, and what to call once the run is over.
func newAccount(variant string) (acc account.Account, goroutines int, done func()) {
	switch variant {
	case "unsafe":
		return &account.Unsafe{}, threads, func() {}
	case "barrier":
		// Two goroutines, with a barrier between each one's read and write:
		// both read the old balance before either writes, so one deposit is
		// lost on every run instead of by chance.
		var bothRead sync.WaitGroup
		bothRead.Add(2)
		acc := &account.Unsafe{BetweenReadAndWrite: func() {
			bothRead.Done() // this goroutine has read the balance
			bothRead.Wait() // wait until the other one has read it too
		}}
		return acc, 2, func() {}
	case "mutex":
		return &account.Mutex{}, threads, func() {}
	case "actor":
		a := account.NewActor()
		return a, threads, a.Close
	}
	panic("unknown variant " + variant) // main checks the variant before any run
}

// line prints one labelled line of the result, with the values aligned.
func line(label, format string, args ...any) {
	fmt.Printf("%-15s %s\n", label, fmt.Sprintf(format, args...))
}

func percent(part, whole int) float64 { return 100 * float64(part) / float64(whole) }

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// fail prints the message and stops the program with exit status 2,
// the status Go's flag package uses for bad arguments.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}

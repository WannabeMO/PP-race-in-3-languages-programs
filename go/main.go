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
	variant := flag.String("variant", "unsafe", strings.Join(variants, " | ")+", or all for a table of every variant")
	runs := flag.Int("runs", 1, "how many times to run the experiment; more than 1 is a stress run")
	flag.Parse()

	if *variant != "all" && !slices.Contains(variants, *variant) {
		fail("unknown variant %q (want %s or all)", *variant, strings.Join(variants, ", "))
	}
	if *runs < 1 {
		fail("-runs must be at least 1, got %d", *runs)
	}

	if *variant == "all" {
		var all []stats
		for _, v := range variants {
			all = append(all, stress(v, *runs))
		}
		printTable(all)
	} else {
		printVariant(stress(*variant, *runs))
	}
}

// stress runs the experiment the given number of times, each time on a fresh
// account, and adds up what every run measured.
func stress(variant string, runs int) stats {
	s := stats{variant: variant, runs: runs}
	for range runs {
		r := run(variant)

		s.goroutines = r.goroutines
		s.balance = r.balance
		s.lost += r.lost
		if r.lost > 0 {
			s.runsWithLoss++
		}
		s.mostLost = max(s.mostLost, r.lost)
		s.total += r.elapsed
	}
	return s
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

// fail prints the message and stops the program with exit status 2,
// the status Go's flag package uses for bad arguments.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}

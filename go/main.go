package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"race/account"
)

const threads, amount = 100, 10

// The two experiments, each with the variants of the account it can run.
// deposit (deposit.go) shows the data race: deposits are lost.
// withdraw (withdraw.go) shows the race condition: the account is overdrawn.
var (
	depositVariants  = []string{"unsafe", "barrier", "mutex", "actor", "cas"}
	withdrawVariants = []string{"check-then-act", "check-then-act-barrier", "mutex", "actor", "cas"}
)

func main() {
	experiment := flag.String("experiment", "deposit", "deposit or withdraw")
	variant := flag.String("variant", "", "the variant to run, or all for a table of every variant (default: the experiment's first variant)")
	runs := flag.Int("runs", 1, "how many times to run the experiment; more than 1 is a stress run")
	flag.Parse()

	var variants []string
	switch *experiment {
	case "deposit":
		variants = depositVariants
	case "withdraw":
		variants = withdrawVariants
	default:
		fail("unknown experiment %q (want deposit or withdraw)", *experiment)
	}
	if *variant == "" {
		*variant = variants[0]
	}
	if *variant != "all" && !slices.Contains(variants, *variant) {
		fail("unknown variant %q for the %s experiment (want %s or all)", *variant, *experiment, strings.Join(variants, ", "))
	}
	if *runs < 1 {
		fail("-runs must be at least 1, got %d", *runs)
	}

	if *variant != "all" {
		variants = []string{*variant}
	}
	switch *experiment {
	case "deposit":
		var all []depositStats
		for _, v := range variants {
			all = append(all, depositStress(v, *runs))
		}
		if len(all) == 1 {
			printDeposit(all[0])
		} else {
			printDepositTable(all)
		}
	case "withdraw":
		var all []withdrawStats
		for _, v := range variants {
			all = append(all, withdrawStress(v, *runs))
		}
		if len(all) == 1 {
			printWithdraw(all[0])
		} else {
			printWithdrawTable(all)
		}
	}
}

// newAccount returns a fresh account of the given variant, how many
// goroutines use it, and what to call once the run is over.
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
	case "check-then-act":
		return &account.CheckThenAct{}, threads, func() {}
	case "check-then-act-barrier":
		// The same trick for Withdraw: both goroutines pass the check
		// before either subtracts, so the account is overdrawn on every run.
		var bothChecked sync.WaitGroup
		bothChecked.Add(2)
		acc := &account.CheckThenAct{BetweenCheckAndAct: func() {
			bothChecked.Done() // this goroutine has passed the check
			bothChecked.Wait() // wait until the other one has passed it too
		}}
		return acc, 2, func() {}
	case "mutex":
		return &account.Mutex{}, threads, func() {}
	case "actor":
		a := account.NewActor()
		return a, threads, a.Close
	case "cas":
		return &account.CAS{}, threads, func() {}
	}
	panic("unknown variant " + variant) // main checks the variant before any run
}

// fail prints the message and stops the program with exit status 2,
// the status Go's flag package uses for bad arguments.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(2)
}

// The withdraw experiment: every goroutine withdraws at the same moment from
// an account that only holds enough for half of them, and the result says
// whether the account was overdrawn. It shows the race condition.

package main

import (
	"sync"
	"time"
)

// withdrawResult is what one run of the withdraw experiment measured.
type withdrawResult struct {
	goroutines int           // how many goroutines withdrew
	allowed    int           // how many withdrawals the starting balance covers
	succeeded  int           // how many withdrawals returned true
	balance    int           // the balance afterwards; below 0 means overdrawn
	elapsed    time.Duration // from starting the goroutines until all had finished
}

// withdrawRun does the withdraw experiment once, on a fresh account.
func withdrawRun(variant string) withdrawResult {
	acc, goroutines, done := newAccount(variant)
	defer done() // as in depositRun: after Balance below has been read

	// Money for half the goroutines. This deposit happens before any
	// goroutine starts, so it cannot race with them.
	allowed := goroutines / 2
	acc.Deposit(allowed * amount)

	// Each goroutine writes only its own element of ok, so they share no
	// variable here. wg.Wait makes their writes visible to this goroutine.
	ok := make([]bool, goroutines)
	start := make(chan struct{}) // start gate: release every goroutine at once
	var wg sync.WaitGroup
	t0 := time.Now()
	for i := range goroutines {
		wg.Go(func() {
			<-start
			ok[i] = acc.Withdraw(amount)
		})
	}
	close(start)
	wg.Wait()
	elapsed := time.Since(t0)

	succeeded := 0
	for _, o := range ok {
		if o {
			succeeded++
		}
	}
	return withdrawResult{
		goroutines: goroutines,
		allowed:    allowed,
		succeeded:  succeeded,
		balance:    acc.Balance(),
		elapsed:    elapsed,
	}
}

// withdrawStats adds up what every run of one variant measured.
type withdrawStats struct {
	variant       string        // which variant was run
	runs          int           // how many runs
	goroutines    int           // goroutines per run
	allowed       int           // withdrawals the starting balance covers, per run
	succeeded     int           // withdrawals that succeeded in the last run
	balance       int           // the balance after the last run
	tooMany       int           // withdrawals beyond the allowed ones, over all runs
	runsOverdrawn int           // runs that ended with a balance below 0
	lowest        int           // the lowest balance after a run
	total         time.Duration // the time of all runs together
}

// withdrawStress runs the withdraw experiment the given number of times, each
// time on a fresh account, and adds up what every run measured.
func withdrawStress(variant string, runs int) withdrawStats {
	s := withdrawStats{variant: variant, runs: runs}
	for i := range runs {
		r := withdrawRun(variant)

		s.goroutines = r.goroutines
		s.allowed = r.allowed
		s.succeeded = r.succeeded
		s.balance = r.balance
		s.tooMany += max(0, r.succeeded-r.allowed)
		if r.balance < 0 {
			s.runsOverdrawn++
		}
		if i == 0 {
			s.lowest = r.balance
		}
		s.lowest = min(s.lowest, r.balance)
		s.total += r.elapsed
	}
	return s
}

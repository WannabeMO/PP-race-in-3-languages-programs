// The deposit experiment: every goroutine deposits at the same moment, and
// the result says how many deposits were lost. It shows the data race.

package main

import (
	"sync"
	"time"
)

// depositResult is what one run of the deposit experiment measured.
type depositResult struct {
	goroutines int           // how many goroutines deposited
	balance    int           // the balance afterwards
	lost       int           // deposits missing from the balance afterwards
	elapsed    time.Duration // from starting the goroutines until all had finished
}

// depositRun does the deposit experiment once, on a fresh account.
func depositRun(variant string) depositResult {
	acc, goroutines, done := newAccount(variant)
	// done runs when depositRun returns, after Balance below has been read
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
	return depositResult{
		goroutines: goroutines,
		balance:    balance,
		lost:       (goroutines*amount - balance) / amount,
		elapsed:    elapsed,
	}
}

// depositStats adds up what every run of one variant measured.
type depositStats struct {
	variant      string        // which variant was run
	runs         int           // how many runs
	goroutines   int           // goroutines per run
	balance      int           // the balance after the last run
	lost         int           // deposits lost over all runs
	runsWithLoss int           // runs that lost at least one deposit
	mostLost     int           // the most deposits lost in a single run
	total        time.Duration // the time of all runs together
}

// depositStress runs the deposit experiment the given number of times, each
// time on a fresh account, and adds up what every run measured.
func depositStress(variant string, runs int) depositStats {
	s := depositStats{variant: variant, runs: runs}
	for range runs {
		r := depositRun(variant)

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

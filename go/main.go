package main

import (
	"flag"
	"fmt"
	"os"
	"sync"
	"time"

	"race/account"
)

const threads, amount = 100, 10

func main() {
	variant := flag.String("variant", "unsafe", "unsafe | barrier | mutex | actor")
	flag.Parse()

	n := threads
	var acc account.Account
	switch *variant {
	case "unsafe":
		acc = &account.Unsafe{}
	case "barrier":
		// Two goroutines, with a barrier between each one's read and write:
		// both read the old balance before either writes, so one deposit is
		// lost on every run instead of by chance.
		n = 2
		var bothRead sync.WaitGroup
		bothRead.Add(n)
		acc = &account.Unsafe{BetweenReadAndWrite: func() {
			bothRead.Done() // this goroutine has read the balance
			bothRead.Wait() // wait until the other one has read it too
		}}
	case "mutex":
		acc = &account.Mutex{}
	case "actor":
		a := account.NewActor()
		defer a.Close()
		acc = a
	default:
		fmt.Fprintf(os.Stderr, "unknown variant %q (want unsafe, barrier, mutex or actor)\n", *variant)
		os.Exit(2)
	}

	start := make(chan struct{}) // start gate: release every goroutine at once
	var wg sync.WaitGroup
	t0 := time.Now()
	for range n {
		wg.Go(func() {
			<-start
			acc.Deposit(amount)
		})
	}
	close(start)
	wg.Wait()
	elapsed := time.Since(t0)

	got, want := acc.Balance(), n*amount
	fmt.Printf("%d threads tried to deposit %d kr. in the bank account. %d kr. is in the balance, there should be %d kr. "+
		"This approach has missed %d times, this took %d ms\n",
		n, amount, got, want, (want-got)/amount, elapsed.Milliseconds())
}

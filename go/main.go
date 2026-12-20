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
	fmt.Printf("variant     %s\n", *variant)
	fmt.Printf("goroutines  %d\n", n)
	fmt.Printf("deposit     %d kr. each\n", amount)
	fmt.Printf("expected    %d kr.\n", want)
	fmt.Printf("balance     %d kr.\n", got)
	fmt.Printf("lost        %d of %d deposits\n", (want-got)/amount, n)
	fmt.Printf("time        %.3f ms\n", float64(elapsed.Microseconds())/1000)
}

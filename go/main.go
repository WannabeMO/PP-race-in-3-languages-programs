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
	variant := flag.String("variant", "unsafe", "unsafe | mutex | actor")
	flag.Parse()

	var acc account.Account
	switch *variant {
	case "unsafe":
		acc = &account.Unsafe{}
	case "mutex":
		acc = &account.Mutex{}
	case "actor":
		a := account.NewActor()
		defer a.Close()
		acc = a
	default:
		fmt.Fprintf(os.Stderr, "unknown variant %q (want unsafe, mutex or actor)\n", *variant)
		os.Exit(2)
	}

	start := make(chan struct{}) // start gate: release every goroutine at once
	var wg sync.WaitGroup
	t0 := time.Now()
	for range threads {
		wg.Go(func() {
			<-start
			acc.Deposit(amount)
		})
	}
	close(start)
	wg.Wait()
	elapsed := time.Since(t0)

	got, want := acc.Balance(), threads*amount
	fmt.Printf("%d threads tried to deposit %d kr. in the bank account. %d kr. is in the balance, there should be %d kr. "+
		"This approach has missed %d times, this took %d ms\n",
		threads, amount, got, want, (want-got)/amount, elapsed.Milliseconds())
}

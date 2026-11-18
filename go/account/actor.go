package account

// Actor confines the balance to one goroutine: repair 2.
// Other goroutines never touch the balance; they send it messages.
// "Do not communicate by sharing memory; share memory by communicating."
type Actor struct {
	requests chan func(balance *int)
}

// NewActor starts the goroutine that owns the balance.
func NewActor() *Actor {
	a := &Actor{requests: make(chan func(*int))}
	go func() {
		balance := 0 // only this goroutine can see this variable
		for req := range a.requests {
			req(&balance)
		}
	}()
	return a
}

func (a *Actor) Deposit(amount int) {
	done := make(chan struct{})
	a.requests <- func(b *int) { *b += amount; close(done) }
	<-done
}

func (a *Actor) Withdraw(amount int) bool {
	ok := make(chan bool)
	a.requests <- func(b *int) {
		if *b < amount {
			ok <- false
			return
		}
		*b -= amount
		ok <- true
	}
	return <-ok
}

func (a *Actor) Balance() int {
	reply := make(chan int)
	a.requests <- func(b *int) { reply <- *b }
	return <-reply
}

// Close stops the owning goroutine. The Actor must not be used afterwards.
func (a *Actor) Close() { close(a.requests) }

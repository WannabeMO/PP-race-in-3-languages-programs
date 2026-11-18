package account

import "sync"

// Mutex guards the balance with a lock: repair 1.
type Mutex struct {
	mu      sync.Mutex
	balance int
}

func (a *Mutex) Deposit(amount int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += amount
}

// Withdraw holds the lock across both the check and the act,
// so no other goroutine can get in between them.
func (a *Mutex) Withdraw(amount int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.balance < amount {
		return false
	}
	a.balance -= amount
	return true
}

func (a *Mutex) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

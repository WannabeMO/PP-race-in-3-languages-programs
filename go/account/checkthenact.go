package account

import "sync"

// CheckThenAct locks every access to the balance, so it has no data race,
// but Withdraw takes the lock twice: once for the check and once for the act.
// Another goroutine can withdraw in between, so the account can be overdrawn:
// a race condition the race detector cannot see. Compare Mutex.Withdraw.
type CheckThenAct struct {
	mu      sync.Mutex
	balance int

	// BetweenCheckAndAct, if set, runs inside Withdraw after the check has
	// passed and before the amount is subtracted. The check-then-act-barrier
	// variant in main.go uses it to force the interleaving that overdraws.
	BetweenCheckAndAct func()
}

func (a *CheckThenAct) Deposit(amount int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.balance += amount
}

// Withdraw releases the lock between the check and the act, so two
// goroutines can both pass the check before either one subtracts.
func (a *CheckThenAct) Withdraw(amount int) bool {
	if a.Balance() < amount { // check: Balance locks and unlocks
		return false
	}
	if a.BetweenCheckAndAct != nil {
		a.BetweenCheckAndAct()
	}
	a.mu.Lock() // act: locks again, but the balance may have changed
	a.balance -= amount
	a.mu.Unlock()
	return true
}

func (a *CheckThenAct) Balance() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.balance
}

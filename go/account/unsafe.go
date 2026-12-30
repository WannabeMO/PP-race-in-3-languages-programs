package account

// Unsafe shares a plain int between goroutines with no synchronisation.
type Unsafe struct {
	balance int

	// BetweenReadAndWrite, if set, runs inside Deposit after the balance has
	// been read and before the new balance is written. The barrier variant in
	// main.go uses it to force the interleaving that loses a deposit.
	BetweenReadAndWrite func()
}

// Deposit is a read-modify-write: two goroutines can read the same value
// and both write value+amount, losing one deposit.
// It is written as two statements so the gap between the read and the write
// is visible; a.balance += amount does exactly the same.
func (a *Unsafe) Deposit(amount int) {
	b := a.balance // read
	if a.BetweenReadAndWrite != nil {
		a.BetweenReadAndWrite()
	}
	a.balance = b + amount // write
}

// Withdraw checks and then acts. Even with a lock around each access,
// another goroutine can withdraw between the check and the act (a race
// condition): see CheckThenAct.
func (a *Unsafe) Withdraw(amount int) bool {
	if a.balance < amount {
		return false
	}
	a.balance -= amount
	return true
}

func (a *Unsafe) Balance() int { return a.balance }

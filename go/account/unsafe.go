package account

// Unsafe shares a plain int between goroutines with no synchronisation.
type Unsafe struct{ balance int }

// Deposit is a read-modify-write: two goroutines can read the same value
// and both write value+amount, losing one deposit.
func (a *Unsafe) Deposit(amount int) { a.balance += amount }

// Withdraw checks and then acts. Even with a lock around each access,
// another goroutine can withdraw between the check and the act (a race condition).
func (a *Unsafe) Withdraw(amount int) bool {
	if a.balance < amount {
		return false
	}
	a.balance -= amount
	return true
}

func (a *Unsafe) Balance() int { return a.balance }

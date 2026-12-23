// Package account holds the shared bank account in several versions:
// unsafe, check-then-act, and the two repairs, mutex and actor.
package account

type Account interface {
	Deposit(amount int)
	Withdraw(amount int) bool
	Balance() int
}

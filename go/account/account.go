// Package account holds the shared bank account in several versions,
// each in its own file.
package account

type Account interface {
	Deposit(amount int)
	Withdraw(amount int) bool
	Balance() int
}

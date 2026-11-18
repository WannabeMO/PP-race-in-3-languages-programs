// Package account holds the shared bank account in three versions
package account

type Account interface {
	Deposit(amount int)
	Withdraw(amount int) bool
	Balance() int
}

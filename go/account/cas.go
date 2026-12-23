package account

import "sync/atomic"

// CAS keeps the balance in an atomic integer and changes it with
// compare-and-set (compare-and-swap): read the balance, compute the new one,
// and store it only if the balance is still what was read. If another
// goroutine changed it in between, nothing is stored and the goroutine tries
// again. No goroutine ever waits for another: a repair without a lock.
type CAS struct {
	balance atomic.Int64

	// retries counts failed compare-and-sets: how often a goroutine had to
	// try again because another one changed the balance first.
	retries atomic.Int64
}

func (a *CAS) Deposit(amount int) {
	var failed int64
	for {
		old := a.balance.Load()
		if a.balance.CompareAndSwap(old, old+int64(amount)) {
			a.addRetries(failed)
			return
		}
		failed++ // another goroutine changed the balance after our Load
	}
}

// Withdraw is check-then-act made atomic by the hardware: the check is
// against the value that was read, and CompareAndSwap only acts if the
// balance is still that value. Compare CheckThenAct.Withdraw, where another
// goroutine can withdraw between the check and the act.
func (a *CAS) Withdraw(amount int) bool {
	var failed int64
	for {
		old := a.balance.Load()
		if old < int64(amount) { // check
			a.addRetries(failed)
			return false
		}
		if a.balance.CompareAndSwap(old, old-int64(amount)) { // act, only if unchanged
			a.addRetries(failed)
			return true
		}
		failed++ // the balance changed between the check and the act: check again
	}
}

func (a *CAS) Balance() int { return int(a.balance.Load()) }

// Retries returns how many compare-and-sets have failed so far.
func (a *CAS) Retries() int { return int(a.retries.Load()) }

// addRetries adds a call's failed compare-and-sets to the shared count once,
// instead of once per failure, so that counting adds as little contention
// as possible to what is being measured.
func (a *CAS) addRetries(n int64) {
	if n > 0 {
		a.retries.Add(n)
	}
}

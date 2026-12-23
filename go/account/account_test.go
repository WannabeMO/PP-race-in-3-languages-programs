package account

import "testing"

// BenchmarkDeposit measures one Deposit on each repair while several
// goroutines deposit into the same account. b.RunParallel starts one
// goroutine per CPU in use, so `go test -bench . -cpu 1,2,4,8` runs it with
// 1, 2, 4 and 8 goroutines at once: from no contention to a lot.
func BenchmarkDeposit(b *testing.B) {
	repairs := []struct {
		name string
		new  func() (acc Account, done func())
	}{
		{"mutex", func() (Account, func()) { return &Mutex{}, func() {} }},
		{"cas", func() (Account, func()) { return &CAS{}, func() {} }},
		{"actor", func() (Account, func()) { a := NewActor(); return a, a.Close }},
	}
	for _, r := range repairs {
		b.Run(r.name, func(b *testing.B) {
			acc, done := r.new()
			defer done()

			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					acc.Deposit(1)
				}
			})

			if acc.Balance() != b.N {
				b.Fatalf("balance %d after %d deposits of 1", acc.Balance(), b.N)
			}
			if c, ok := acc.(*CAS); ok {
				// How often a compare-and-set had to be retried, per deposit.
				b.ReportMetric(float64(c.Retries())/float64(b.N), "retries/op")
			}
		})
	}
}

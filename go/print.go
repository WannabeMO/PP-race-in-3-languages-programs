// Printing the stats of a stress run, either as labelled lines for one
// variant or as a table of several, for each of the two experiments.

package main

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

// printDeposit prints the deposit stats of one variant, one labelled line per value.
func printDeposit(s depositStats) {
	deposits := s.runs * s.goroutines
	line("variant", "%s", s.variant)
	line("runs", "%d", s.runs)
	line("goroutines", "%d per run", s.goroutines)
	line("deposit", "%d kr. each", amount)
	line("expected", "%d kr. per run", s.goroutines*amount)
	if s.runs == 1 {
		// Over many runs the balance differs from run to run, so it is
		// only shown for a single run.
		line("balance", "%d kr.", s.balance)
	}
	line("lost", "%d of %d deposits (%.2f%%)", s.lost, deposits, percent(s.lost, deposits))
	line("runs with loss", "%d of %d (%.1f%%)", s.runsWithLoss, s.runs, percent(s.runsWithLoss, s.runs))
	line("most lost", "%d in one run", s.mostLost)
	line("time", "%.3f ms per run on average, %.3f ms in total", avgMs(s.total, s.runs), ms(s.total))
}

// printDepositTable prints the deposit stats of several variants as a table,
// one row per variant. Every variant has the same number of runs.
func printDepositTable(all []depositStats) {
	fmt.Printf("%d runs of each variant, each goroutine depositing %d kr.\n\n", all[0].runs, amount)
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(t, "Variant\tGoroutines\tDeposits lost\tRuns with a loss\tMost lost in one run\tAvg. time per run")
	for _, s := range all {
		deposits := s.runs * s.goroutines
		fmt.Fprintf(t, "%s\t%d\t%d of %d (%.2f%%)\t%d (%.1f%%)\t%d\t%.3f ms\n",
			s.variant, s.goroutines,
			s.lost, deposits, percent(s.lost, deposits),
			s.runsWithLoss, percent(s.runsWithLoss, s.runs),
			s.mostLost, avgMs(s.total, s.runs))
	}
	t.Flush()
}

// printWithdraw prints the withdraw stats of one variant, one labelled line per value.
func printWithdraw(s withdrawStats) {
	line("variant", "%s", s.variant)
	line("runs", "%d", s.runs)
	line("goroutines", "%d per run", s.goroutines)
	line("withdrawal", "%d kr. each", amount)
	line("start balance", "%d kr. per run", s.allowed*amount)
	line("allowed", "%d per run", s.allowed)
	if s.runs == 1 {
		// As for deposits: these differ from run to run.
		line("succeeded", "%d", s.succeeded)
		line("balance", "%d kr.", s.balance)
	}
	line("overdrawn", "%d of %d runs (%.1f%%)", s.runsOverdrawn, s.runs, percent(s.runsOverdrawn, s.runs))
	line("too many", "%d over all runs", s.tooMany)
	line("lowest", "%d kr. after one run", s.lowest)
	line("time", "%.3f ms per run on average, %.3f ms in total", avgMs(s.total, s.runs), ms(s.total))
}

// printWithdrawTable prints the withdraw stats of several variants as a table,
// one row per variant. Every variant has the same number of runs.
func printWithdrawTable(all []withdrawStats) {
	fmt.Printf("%d runs of each variant, each goroutine withdrawing %d kr. from an account that covers half of them\n\n", all[0].runs, amount)
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(t, "Variant\tGoroutines\tRuns overdrawn\tWithdrawals too many\tLowest balance\tAvg. time per run")
	for _, s := range all {
		fmt.Fprintf(t, "%s\t%d\t%d (%.1f%%)\t%d\t%d kr.\t%.3f ms\n",
			s.variant, s.goroutines,
			s.runsOverdrawn, percent(s.runsOverdrawn, s.runs),
			s.tooMany, s.lowest, avgMs(s.total, s.runs))
	}
	t.Flush()
}

// line prints one labelled line, with the values aligned.
func line(label, format string, args ...any) {
	fmt.Printf("%-15s %s\n", label, fmt.Sprintf(format, args...))
}

func percent(part, whole int) float64 { return 100 * float64(part) / float64(whole) }

func avgMs(total time.Duration, runs int) float64 { return ms(total) / float64(runs) }

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

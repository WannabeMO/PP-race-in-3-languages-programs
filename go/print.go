// Printing the stats of a stress run, either as labelled lines for one
// variant or as a table of several.

package main

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

// stats adds up what every run of one variant measured.
type stats struct {
	variant      string        // which variant was run
	runs         int           // how many runs
	goroutines   int           // goroutines per run
	balance      int           // the balance after the last run
	lost         int           // deposits lost over all runs
	runsWithLoss int           // runs that lost at least one deposit
	mostLost     int           // the most deposits lost in a single run
	total        time.Duration // the time of all runs together
}

func (s stats) deposits() int { return s.runs * s.goroutines }

func (s stats) avgMs() float64 { return ms(s.total) / float64(s.runs) }

// printvariant prints the stats of one variant, one labelled line per value.
func printVariant(s stats) {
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
	line("lost", "%d of %d deposits (%.2f%%)", s.lost, s.deposits(), percent(s.lost, s.deposits()))
	line("runs with loss", "%d of %d (%.1f%%)", s.runsWithLoss, s.runs, percent(s.runsWithLoss, s.runs))
	line("most lost", "%d in one run", s.mostLost)
	line("time", "%.3f ms per run on average, %.3f ms in total", s.avgMs(), ms(s.total))
}

// printTable prints the stats of several variants as a table, one row per
// variant. Every variant has the same number of runs.
func printTable(all []stats) {
	fmt.Printf("%d runs of each variant, each goroutine depositing %d kr.\n\n", all[0].runs, amount)
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(t, "Variant\tGoroutines\tDeposits lost\tRuns with a loss\tMost lost in one run\tAvg. time per run")
	for _, s := range all {
		fmt.Fprintf(t, "%s\t%d\t%d of %d (%.2f%%)\t%d (%.1f%%)\t%d\t%.3f ms\n",
			s.variant, s.goroutines,
			s.lost, s.deposits(), percent(s.lost, s.deposits()),
			s.runsWithLoss, percent(s.runsWithLoss, s.runs),
			s.mostLost, s.avgMs())
	}
	t.Flush()
}

// line prints one labelled line, with the values aligned.
func line(label, format string, args ...any) {
	fmt.Printf("%-15s %s\n", label, fmt.Sprintf(format, args...))
}

func percent(part, whole int) float64 { return 100 * float64(part) / float64(whole) }

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

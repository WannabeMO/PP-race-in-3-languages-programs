package Java;

import java.util.ArrayList;
import java.util.List;

//What one stress run of a variant measured, and how it is printed.
//The labels and the table are the same as in the Go (print.go) and Rust (stats.rs) programs
public record Stats(String variant, int threads, int runs, int balance, long lost, int runsWithLoss, int mostLost, double totalMs){

    long deposits(){ return (long) runs * threads; }
    double lostPercent(){ return 100.0 * lost / deposits(); }
    double runsWithLossPercent(){ return 100.0 * runsWithLoss / runs; }
    double msPerRun(){ return totalMs / runs; }

    //Prints the stats of one variant, one labelled line per value
    public void print(){
        line("variant", variant);
        line("runs", "" + runs);
        line("threads", threads + " per run");
        line("deposit", Main.AMOUNT + " kr. each");
        line("expected", threads * Main.AMOUNT + " kr. per run");
        if(runs == 1){
            //Over many runs the balance differs from run to run, so it is only shown for a single run
            line("balance", balance + " kr.");
        }
        line("lost", String.format("%d of %d deposits (%.2f%%)", lost, deposits(), lostPercent()));
        line("runs with loss", String.format("%d of %d (%.1f%%)", runsWithLoss, runs, runsWithLossPercent()));
        line("most lost", mostLost + " in one run");
        line("time", String.format("%.3f ms per run on average, %.3f ms in total", msPerRun(), totalMs));
    }

    //One labelled line, with the values aligned
    static void line(String label, String value){
        System.out.printf("%-15s %s%n", label, value);
    }

    //Prints the stats of several variants as a table, one row per variant
    public static void printTable(List<Stats> all){
        System.out.printf("%d runs of each variant, each thread depositing %d kr.%n%n", all.get(0).runs(), Main.AMOUNT);
        List<String[]> rows = new ArrayList<>();
        rows.add(new String[]{"Variant", "Threads", "Deposits lost", "Runs with a loss", "Most lost in one run", "Avg. time per run"});
        for(Stats s : all){
            rows.add(new String[]{
                s.variant(),
                "" + s.threads(),
                String.format("%d of %d (%.2f%%)", s.lost(), s.deposits(), s.lostPercent()),
                String.format("%d (%.1f%%)", s.runsWithLoss(), s.runsWithLossPercent()),
                "" + s.mostLost(),
                String.format("%.3f ms", s.msPerRun())
            });
        }
        //Every column is as wide as its widest cell, with 2 spaces between columns
        int[] width = new int[rows.get(0).length];
        for(String[] row : rows){
            for(int c = 0; c < row.length; c++){
                width[c] = Math.max(width[c], row[c].length());
            }
        }
        for(String[] row : rows){
            StringBuilder out = new StringBuilder();
            for(int c = 0; c < row.length; c++){
                out.append(c == row.length - 1 ? row[c] : String.format("%-" + (width[c] + 2) + "s", row[c]));
            }
            System.out.println(out);
        }
    }
}

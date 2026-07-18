package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "gradeavg: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("gradeavg", flag.ContinueOnError)
	fs.SetOutput(stderr)
	weightsPath := fs.String("weights", "", "json file mapping column to weight")
	asJSON := fs.Bool("json", false, "print results as json")
	order := fs.String("sort", "name", "sort results by name or average")
	minAvg := fs.Float64("min", 0, "hide students below this average")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: gradeavg grades.csv --weights w.json [--json] [--sort average] [--min 70]")
		fs.PrintDefaults()
	}

	flags, positional := splitArgs(args)
	if err := fs.Parse(append(flags, positional...)); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected one csv path, got %d", fs.NArg())
	}
	if *weightsPath == "" {
		fs.Usage()
		return fmt.Errorf("--weights is required")
	}
	if *order != "name" && *order != "average" {
		return fmt.Errorf("unknown sort order %q", *order)
	}

	w, err := LoadWeights(*weightsPath)
	if err != nil {
		return err
	}
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		return fmt.Errorf("open csv: %w", err)
	}
	defer f.Close()

	results, err := Compute(f, w)
	if err != nil {
		return err
	}
	results = filter(results, *minAvg)
	if *order == "average" {
		sort.SliceStable(results, func(i, j int) bool { return results[i].Average > results[j].Average })
	}
	if *asJSON {
		return writeJSON(stdout, results)
	}
	return writeTable(stdout, results)
}

// splitArgs lets flags come before or after the csv path, so both
// "gradeavg --weights w.json grades.csv" and the documented trailing form work.
func splitArgs(args []string) (flags, positional []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || a == "-" {
			positional = append(positional, a)
			continue
		}
		flags = append(flags, a)
		if strings.Contains(a, "=") || a == "--json" || a == "-json" || a == "-h" || a == "--help" {
			continue
		}
		if i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, positional
}

func filter(results []Result, min float64) []Result {
	if min <= 0 {
		return results
	}
	kept := results[:0]
	for _, r := range results {
		if r.Average >= min {
			kept = append(kept, r)
		}
	}
	return kept
}

func writeJSON(w io.Writer, results []Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

func writeTable(w io.Writer, results []Result) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "student\taverage\tused\tskipped")
	for _, r := range results {
		fmt.Fprintf(tw, "%s\t%.2f\t%s\t%s\n", r.Student, r.Average, joinOrDash(r.Used), joinOrDash(r.Skipped))
	}
	return tw.Flush()
}

func joinOrDash(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	return strings.Join(items, ",")
}

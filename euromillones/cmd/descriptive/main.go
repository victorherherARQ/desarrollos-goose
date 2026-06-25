// Command descriptive computes the descriptive statistics over the
// draws stored in the SQLite database and prints them as Markdown
// tables on standard output.
//
// Usage:
//
//	go run ./cmd/descriptive -db data/euromillones.db
//
// The flag -top N limits the "most frequent" tables to the N
// highest-ranked entries (default 10). Pass -top 0 to print all
// 50 numbers / 12 stars.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/vhdez/euromillones/internal/analysis"
	"github.com/vhdez/euromillones/internal/db"
	"github.com/vhdez/euromillones/internal/model"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("descriptive: %v", err)
	}
}

func run() error {
	var (
		dbPath = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		top    = flag.Int("top", 10, "show only the top N most frequent numbers/stars (0 = all)")
	)
	flag.Parse()

	repo, err := db.Open(*dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer repo.Close()

	draws, err := repo.GetAll()
	if err != nil {
		return fmt.Errorf("read draws: %w", err)
	}
	if len(draws) == 0 {
		return fmt.Errorf("no draws in %s (run cmd/ingest first)", *dbPath)
	}

	printReport(draws, *top)
	return nil
}

// printReport is split out so it can be exercised with hand-built
// fixtures if a future test wants to assert on the rendered output.
func printReport(draws []model.Draw, top int) {
	out := os.Stdout

	fmt.Fprintln(out, "# Euromillones — Descriptive analysis")
	fmt.Fprintf(out, "_Source: %d draws_\n\n", len(draws))

	// --- Number / Star frequencies ---------------------------------------
	nums, stars := analysis.NumberFrequencies(draws)
	printTopNumbers(out, nums, draws, top)
	fmt.Fprintln(out)
	printTopStars(out, stars, draws, top)
	fmt.Fprintln(out)

	// --- Sum statistics ---------------------------------------------------
	mean, std, mn, mx := analysis.SumStatistics(draws)
	fmt.Fprintln(out, "## Sum of the five main numbers per draw")
	fmt.Fprintln(out, "| Metric | Value |")
	fmt.Fprintln(out, "|---|---|")
	fmt.Fprintf(out, "| Draws | %d |\n", len(draws))
	fmt.Fprintf(out, "| Mean  | %.4f |\n", mean)
	fmt.Fprintf(out, "| Std (population) | %.4f |\n", std)
	fmt.Fprintf(out, "| Min   | %.0f |\n", mn)
	fmt.Fprintf(out, "| Max   | %.0f |\n", mx)
	fmt.Fprintln(out)

	// --- Parity distribution ---------------------------------------------
	odd, even := analysis.ParityDistribution(draws)
	fmt.Fprintln(out, "## Parity distribution (count of odd / even numbers per draw)")
	fmt.Fprintln(out, "| #Odd | Draws | #Even | Draws |")
	fmt.Fprintln(out, "|---:|---:|---:|---:|")
	for k := 0; k <= model.NumNumbers; k++ {
		fmt.Fprintf(out, "| %d | %d | %d | %d |\n",
			k, odd[k], model.NumNumbers-k, even[model.NumNumbers-k])
	}
	fmt.Fprintln(out)

	// --- Decade distribution ---------------------------------------------
	dec := analysis.DecadalDistribution(draws)
	keys := make([]string, 0, len(dec))
	for k := range dec {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Fprintln(out, "## Draws per decade")
	fmt.Fprintln(out, "| Decade | Draws | Share |")
	fmt.Fprintln(out, "|---|---:|---:|")
	for _, k := range keys {
		share := 100.0 * float64(dec[k]) / float64(len(draws))
		fmt.Fprintf(out, "| %s | %d | %.2f%% |\n", k, dec[k], share)
	}
}

// rankedNumber pairs a value (1..50) with its frequency, used for
// the "top N" tables.
type rankedNumber struct {
	value int
	count int
}

// printTopNumbers renders a Markdown table of the most (or least)
// frequent main numbers. If top == 0 every value is printed in
// numeric order.
func printTopNumbers(out *os.File, nums [50]int, draws []model.Draw, top int) {
	fmt.Fprintln(out, "## Main number frequencies")
	if top <= 0 || top > 50 {
		// Print every number, sorted by value.
		fmt.Fprintln(out, "| # | Count | Share |")
		fmt.Fprintln(out, "|---:|---:|---:|")
		for i, c := range nums {
			share := 100.0 * float64(c) / float64(5*len(draws))
			fmt.Fprintf(out, "| %d | %d | %.2f%% |\n", i+1, c, share)
		}
		return
	}

	// Rank by frequency descending, breaking ties by value ascending.
	all := make([]rankedNumber, 50)
	for i, c := range nums {
		all[i] = rankedNumber{value: i + 1, count: c}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].count != all[j].count {
			return all[i].count > all[j].count
		}
		return all[i].value < all[j].value
	})

	fmt.Fprintf(out, "_Top %d of 50 (highest frequency first)_\n\n", top)
	fmt.Fprintln(out, "Rank | # | Count | Share")
	fmt.Fprintln(out, "---:|---:|---:|---:")
	for i := 0; i < top; i++ {
		share := 100.0 * float64(all[i].count) / float64(5*len(draws))
		fmt.Fprintf(out, "| %d | %d | %d | %.2f%% |\n",
			i+1, all[i].value, all[i].count, share)
	}
}

func printTopStars(out *os.File, stars [12]int, draws []model.Draw, top int) {
	fmt.Fprintln(out, "## Star frequencies")
	if top <= 0 || top > 12 {
		fmt.Fprintln(out, "| # | Count | Share |")
		fmt.Fprintln(out, "|---:|---:|---:|")
		for i, c := range stars {
			share := 100.0 * float64(c) / float64(2*len(draws))
			fmt.Fprintf(out, "| %d | %d | %.2f%% |\n", i+1, c, share)
		}
		return
	}

	all := make([]rankedNumber, 12)
	for i, c := range stars {
		all[i] = rankedNumber{value: i + 1, count: c}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].count != all[j].count {
			return all[i].count > all[j].count
		}
		return all[i].value < all[j].value
	})

	fmt.Fprintf(out, "_Top %d of 12 (highest frequency first)_\n\n", top)
	fmt.Fprintln(out, "Rank | # | Count | Share")
	fmt.Fprintln(out, "---:|---:|---:|---:")
	for i := 0; i < top; i++ {
		share := 100.0 * float64(all[i].count) / float64(2*len(draws))
		fmt.Fprintf(out, "| %d | %d | %d | %.2f%% |\n",
			i+1, all[i].value, all[i].count, share)
	}
}

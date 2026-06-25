// Command approach_01_yearly runs the "yearly" statistical
// approach over the Euromillones draw corpus.
//
// It groups the corpus by calendar year, computes an omnibus
// chi-squared statistic (and p-value) for both the main numbers
// and the stars across all years, and reports the per-number
// linear trends (slope, p-value, direction) across years.
//
// Output:
//   - Markdown table on stdout.
//   - JSON dump of the same data in reports/approach_01_yearly.json.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/vhdez/euromillones/internal/analysis"
	"github.com/vhdez/euromillones/internal/db"
	"github.com/vhdez/euromillones/internal/model"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("approach_01_yearly: %v", err)
	}
}

func run() error {
	var (
		dbPath  = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		outDir  = flag.String("out", "reports", "directory where the JSON report is written")
		topN    = flag.Int("top", 10, "show only the top N trending numbers")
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

	// Per-year counts for the segment table.
	segments := analysis.SegmentByYear(draws)
	years := make([]int, 0, len(segments))
	for y := range segments {
		years = append(years, y)
	}
	sort.Ints(years)

	// Omnibus chi-squared.
	numsChi2, starsChi2, numsP, starsP := analysis.ChiSquaredByYear(draws)

	// Per-number trends.
	trends := analysis.TrendingNumbers(draws)

	// Print and dump.
	printYearlyReport(os.Stdout, draws, years, segments, numsChi2, starsChi2, numsP, starsP, trends, *topN)

	// JSON dump.
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	jsonPath := filepath.Join(*outDir, "approach_01_yearly.json")
	if err := writeYearlyJSON(jsonPath, draws, segments, numsChi2, starsChi2, numsP, starsP, trends); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "approach_01_yearly: JSON written to %s\n", jsonPath)
	return nil
}

// printYearlyReport renders the human-readable Markdown report.
func printYearlyReport(out *os.File, draws []model.Draw, years []int, segments map[int][]model.Draw,
	numsChi2, starsChi2, numsP, starsP float64, trends []analysis.NumberTrend, topN int) {
	fmt.Fprintln(out, "# Approach 01 — Yearly analysis")
	fmt.Fprintf(out, "_Source: %d draws spanning %d–%d (%d years)_\n\n",
		len(draws), years[0], years[len(years)-1], len(years))

	// Per-year table.
	fmt.Fprintln(out, "## Draws per year")
	fmt.Fprintln(out, "| Year | Draws |")
	fmt.Fprintln(out, "|---:|---:|")
	for _, y := range years {
		fmt.Fprintf(out, "| %d | %d |\n", y, len(segments[y]))
	}
	fmt.Fprintln(out)

	// Omnibus chi-squared.
	fmt.Fprintln(out, "## Omnibus chi-squared across years")
	fmt.Fprintln(out, "| Statistic | Chi² | df | p-value |")
	fmt.Fprintln(out, "|---|---:|---:|---:|")
	dfNums := len(years) * (model.MaxNumber - 1)
	dfStars := len(years) * (model.MaxStar - 1)
	fmt.Fprintf(out, "| Main numbers | %.4f | %d | %.4f |\n", numsChi2, dfNums, numsP)
	fmt.Fprintf(out, "| Stars        | %.4f | %d | %.4f |\n", starsChi2, dfStars, starsP)
	fmt.Fprintln(out)

	// Trending numbers.
	fmt.Fprintf(out, "## Trending numbers (top %d by p-value)\n\n", topN)
	fmt.Fprintln(out, "| N | Slope (per year) | p-value | Direction |")
	fmt.Fprintln(out, "|---:|---:|---:|---|")
	for i := 0; i < topN && i < len(trends); i++ {
		tr := trends[i]
		fmt.Fprintf(out, "| %d | %.6f | %.6f | %s |\n",
			tr.N, tr.Slope, tr.PValue, tr.Direction)
	}
}

// yearlyReport is the on-disk JSON shape.
type yearlyReport struct {
	Generated  string                  `json:"generated_at"`
	NumDraws   int                     `json:"num_draws"`
	NumYears   int                     `json:"num_years"`
	YearRange  [2]int                  `json:"year_range"`
	Omnibus    yearlyOmnibus           `json:"omnibus"`
	PerYear    map[string]int          `json:"per_year"`
	Trends     []analysis.NumberTrend  `json:"trends"`
}

type yearlyOmnibus struct {
	NumChi2   float64 `json:"nums_chi2"`
	NumP      float64 `json:"nums_p"`
	NumDF     int     `json:"nums_df"`
	StarChi2  float64 `json:"stars_chi2"`
	StarP     float64 `json:"stars_p"`
	StarDF    int     `json:"stars_df"`
}

// writeYearlyJSON dumps the report to a JSON file.
func writeYearlyJSON(path string, draws []model.Draw, segments map[int][]model.Draw,
	numsChi2, starsChi2, numsP, starsP float64, trends []analysis.NumberTrend) error {
	years := make([]int, 0, len(segments))
	for y := range segments {
		years = append(years, y)
	}
	sort.Ints(years)
	perYear := make(map[string]int, len(years))
	for _, y := range years {
		perYear[fmt.Sprintf("%d", y)] = len(segments[y])
	}
	rep := yearlyReport{
		Generated: time.Now().Format(time.RFC3339),
		NumDraws:  len(draws),
		NumYears:  len(years),
		YearRange: [2]int{years[0], years[len(years)-1]},
		Omnibus: yearlyOmnibus{
			NumChi2:  numsChi2,
			NumP:     numsP,
			NumDF:    len(years) * (model.MaxNumber - 1),
			StarChi2: starsChi2,
			StarP:    starsP,
			StarDF:   len(years) * (model.MaxStar - 1),
		},
		PerYear: perYear,
		Trends:  trends,
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

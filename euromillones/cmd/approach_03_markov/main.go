// Command approach_03_markov runs the first-order Markov analysis
// over the Euromillones draw corpus.
//
// It builds the 50x50 transition matrix, computes the Wald-
// Wolfowitz runs test for every main number, and surfaces the
// transitions whose chi-squared deviation from independence
// exceeds a configurable threshold.
//
// Output:
//   - Markdown tables on stdout.
//   - JSON dump in reports/approach_03_markov.json.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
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
		log.Fatalf("approach_03_markov: %v", err)
	}
}

func run() error {
	var (
		dbPath    = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		outDir    = flag.String("out", "reports", "directory where the JSON report is written")
		chi2Thr   = flag.Float64("chi2", 10.0, "chi-squared threshold for surfacing transitions")
		topRuns   = flag.Int("top-runs", 10, "show top N numbers by |z-score|")
		topTrans  = flag.Int("top-trans", 20, "show top N transitions by chi-squared")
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

	mat := analysis.TransitionMatrix(draws)
	transitions := analysis.FirstOrderMarkov(draws, *chi2Thr)

	// Runs test for every main number.
	runs := make([]runsRow, 0, model.MaxNumber)
	for n := 1; n <= model.MaxNumber; n++ {
		obs, exp, z := analysis.RunTest(draws, n)
		runs = append(runs, runsRow{N: n, Observed: obs, Expected: exp, ZScore: z})
	}
	// Sort by |z| descending for the "most striking" view.
	sort.SliceStable(runs, func(i, j int) bool {
		ai := math.Abs(runs[i].ZScore)
		aj := math.Abs(runs[j].ZScore)
		if ai != aj {
			return ai > aj
		}
		return runs[i].N < runs[j].N
	})

	printMarkovReport(os.Stdout, draws, transitions, runs, *chi2Thr, *topRuns, *topTrans)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	jsonPath := filepath.Join(*outDir, "approach_03_markov.json")
	if err := writeMarkovJSON(jsonPath, draws, mat, transitions, runs, *chi2Thr); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "approach_03_markov: JSON written to %s\n", jsonPath)
	return nil
}

// runsRow mirrors analysis.RunTest for JSON output.
type runsRow struct {
	N        int     `json:"n"`
	Observed float64 `json:"observed_runs"`
	Expected float64 `json:"expected_runs"`
	ZScore   float64 `json:"z_score"`
}

func printMarkovReport(out *os.File, draws []model.Draw,
	transitions []analysis.NumberTransition, runs []runsRow,
	chi2Thr float64, topRuns, topTrans int) {
	fmt.Fprintln(out, "# Approach 03 — Markov analysis")
	fmt.Fprintf(out, "_Source: %d draws_\n\n", len(draws))

	// Run test summary.
	fmt.Fprintf(out, "## Runs test (top %d by |z|)\n\n", topRuns)
	fmt.Fprintln(out, "| N | Observed runs | Expected runs | z-score |")
	fmt.Fprintln(out, "|---:|---:|---:|---:|")
	for i := 0; i < topRuns && i < len(runs); i++ {
		r := runs[i]
		fmt.Fprintf(out, "| %d | %.0f | %.4f | %.4f |\n",
			r.N, r.Observed, r.Expected, r.ZScore)
	}
	fmt.Fprintln(out)

	// Significant transitions.
	fmt.Fprintf(out, "## First-order Markov transitions (chi² >= %.2f, top %d)\n\n",
		chi2Thr, topTrans)
	if len(transitions) == 0 {
		fmt.Fprintln(out, "_No transitions crossed the threshold._")
	} else {
		fmt.Fprintln(out, "| From | To | Count | Expected | Chi² |")
		fmt.Fprintln(out, "|---:|---:|---:|---:|---:|")
		for i := 0; i < topTrans && i < len(transitions); i++ {
			tr := transitions[i]
			fmt.Fprintf(out, "| %d | %d | %d | %.4f | %.4f |\n",
				tr.From, tr.To, tr.Count, tr.Expected, tr.Chi2)
		}
	}
}

type markovReport struct {
	Generated   string                        `json:"generated_at"`
	NumDraws    int                           `json:"num_draws"`
	Chi2Thresh  float64                       `json:"chi2_threshold"`
	NumTrans    int                           `json:"num_transitions_above_threshold"`
	Transitions []analysis.NumberTransition   `json:"transitions"`
	Runs        []runsRow                     `json:"runs"`
}

func writeMarkovJSON(path string, draws []model.Draw, mat [50][50]int,
	transitions []analysis.NumberTransition, runs []runsRow, chi2Thr float64) error {
	_ = mat // transition matrix is large (50x50); not dumped to keep the JSON readable.
	rep := markovReport{
		Generated:   time.Now().Format(time.RFC3339),
		NumDraws:    len(draws),
		Chi2Thresh:  chi2Thr,
		NumTrans:    len(transitions),
		Transitions: transitions,
		Runs:        runs,
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

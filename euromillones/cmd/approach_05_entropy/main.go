// Command approach_05_entropy runs the F7b "entropy and mutual
// information" approach over the Euromillones draw corpus.
//
// It computes:
//
//   - Shannon entropy (in bits) of the marginal main-number
//     and star distributions, together with their theoretical
//     maxima log2(n),
//   - the top / bottom 10 pairs of main numbers ranked by
//     mutual information in bits (the 50x50 MI matrix is
//     computed in full but only the strongest off-diagonal
//     pairs are surfaced to keep the report readable),
//   - the lagged mutual information between the per-draw sum
//     at time t and the sum at time t+lag, for lags 1..maxLag,
//   - the "coverage" fraction: how many of the 2,118,760
//     possible 5-of-50 combinations have appeared at least once.
//
// Output:
//   - Markdown tables on stdout.
//   - JSON dump in reports/approach_05_entropy.json.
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
		log.Fatalf("approach_05_entropy: %v", err)
	}
}

func run() error {
	var (
		dbPath  = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		outDir  = flag.String("out", "reports", "directory where the JSON report is written")
		maxLag  = flag.Int("max-lag", 10, "maximum lag for the sum autocorrelation MI")
		topN    = flag.Int("top", 10, "how many top MI pairs to surface")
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

	hN := analysis.EntropyNumber(draws)
	hS := analysis.EntropyStars(draws)
	maxHN := analysis.MaxEntropyUniform(model.MaxNumber)
	maxHS := analysis.MaxEntropyUniform(model.MaxStar)

	miMatrix := analysis.MutualInfoNumbers(draws)
	miLag := analysis.MutualInfoSumAutocorr(draws, *maxLag)

	covered, total := analysis.CoverageDraws(draws)

	printEntropyReport(os.Stdout, draws, hN, hS, maxHN, maxHS,
		miMatrix, miLag, covered, total, *topN)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	jsonPath := filepath.Join(*outDir, "approach_05_entropy.json")
	if err := writeEntropyJSON(jsonPath, draws, hN, hS, maxHN, maxHS,
		miMatrix, miLag, covered, total, *maxLag); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "approach_05_entropy: JSON written to %s\n", jsonPath)
	return nil
}

// miPair is a sortable representation of (n1, n2, mi).
type miPair struct {
	N1, N2 int
	MI     float64
}

func topMIPairs(matrix []float64, n int) []miPair {
	out := make([]miPair, 0, model.MaxNumber*(model.MaxNumber-1)/2)
	for i := 0; i < model.MaxNumber; i++ {
		for j := i + 1; j < model.MaxNumber; j++ {
			out = append(out, miPair{N1: i + 1, N2: j + 1, MI: matrix[i*model.MaxNumber+j]})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].MI != out[j].MI {
			return out[i].MI > out[j].MI
		}
		if out[i].N1 != out[j].N1 {
			return out[i].N1 < out[j].N1
		}
		return out[i].N2 < out[j].N2
	})
	if n > len(out) {
		n = len(out)
	}
	return out[:n]
}

func printEntropyReport(out *os.File, draws []model.Draw,
	hN, hS, maxHN, maxHS float64,
	miMatrix []float64, miLag []float64,
	covered, total int, topN int) {
	fmt.Fprintln(out, "# Approach 05 — Entropy and mutual information")
	fmt.Fprintf(out, "_Source: %d draws_\n\n", len(draws))

	// Shannon entropy.
	fmt.Fprintln(out, "## Shannon entropy (bits)")
	fmt.Fprintln(out, "| Population | Observed H | Max H = log₂(n) | Efficiency H/Hmax |")
	fmt.Fprintln(out, "|---|---:|---:|---:|")
	fmt.Fprintf(out, "| Main numbers | %.6f | %.6f | %.6f |\n", hN, maxHN, hN/maxHN)
	fmt.Fprintf(out, "| Stars        | %.6f | %.6f | %.6f |\n", hS, maxHS, hS/maxHS)
	fmt.Fprintln(out)

	// Mutual information top pairs.
	fmt.Fprintf(out, "## Mutual information — top %d main-number pairs (bits)\n\n", topN)
	pairs := topMIPairs(miMatrix, topN)
	fmt.Fprintln(out, "| n1 | n2 | MI (bits) |")
	fmt.Fprintln(out, "|---:|---:|---:|")
	for _, p := range pairs {
		fmt.Fprintf(out, "| %d | %d | %.6f |\n", p.N1, p.N2, p.MI)
	}
	fmt.Fprintln(out)

	// Mutual information sum autocorrelation.
	fmt.Fprintln(out, "## Lagged MI: per-draw sum at t vs t+lag (bits)")
	fmt.Fprintln(out, "| Lag | MI (bits) |")
	fmt.Fprintln(out, "|---:|---:|")
	for lag, mi := range miLag {
		fmt.Fprintf(out, "| %d | %.6f |\n", lag+1, mi)
	}
	fmt.Fprintln(out)

	// Coverage.
	fmt.Fprintln(out, "## Combination coverage")
	fmt.Fprintln(out, "| Metric | Value |")
	fmt.Fprintln(out, "|---|---:|")
	fmt.Fprintf(out, "| Distinct combinations observed | %d |\n", covered)
	fmt.Fprintf(out, "| Total combinations C(50,5) | %d |\n", total)
	fmt.Fprintf(out, "| Coverage fraction | %.8f |\n", float64(covered)/float64(total))
	fmt.Fprintf(out, "| Coverage percent | %.4f%% |\n\n", 100*float64(covered)/float64(total))
}

type entropyReport struct {
	Generated       string    `json:"generated_at"`
	NumDraws        int       `json:"num_draws"`
	EntropyNum      float64   `json:"entropy_numbers_bits"`
	EntropyStar     float64   `json:"entropy_stars_bits"`
	MaxEntropyNum   float64   `json:"max_entropy_numbers_bits"`
	MaxEntropyStar  float64   `json:"max_entropy_stars_bits"`
	MIMatrix        []float64 `json:"mi_numbers_matrix"` // length 2500
	MITopPairs      []miPair  `json:"mi_numbers_top_pairs"`
	MISumAutocorr   []float64 `json:"mi_sum_autocorr"`
	Covered         int       `json:"combinations_covered"`
	Total           int       `json:"combinations_total"`
	CoverageFraction float64  `json:"coverage_fraction"`
}

func writeEntropyJSON(path string, draws []model.Draw,
	hN, hS, maxHN, maxHS float64,
	miMatrix []float64, miLag []float64,
	covered, total, maxLag int) error {
	rep := entropyReport{
		Generated:        time.Now().Format(time.RFC3339),
		NumDraws:         len(draws),
		EntropyNum:       hN,
		EntropyStar:      hS,
		MaxEntropyNum:    maxHN,
		MaxEntropyStar:   maxHS,
		MIMatrix:         miMatrix,
		MITopPairs:       topMIPairs(miMatrix, 20),
		MISumAutocorr:    miLag,
		Covered:          covered,
		Total:            total,
		CoverageFraction: float64(covered) / float64(total),
	}
	if math.IsNaN(rep.CoverageFraction) {
		rep.CoverageFraction = 0
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

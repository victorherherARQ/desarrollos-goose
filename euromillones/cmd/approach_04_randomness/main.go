// Command approach_04_randomness runs the F7b "randomness tests"
// approach over the Euromillones draw corpus.
//
// It computes:
//
//   - the omnibus Pearson chi-squared for main numbers and stars
//     against a uniform null,
//   - the Kolmogorov-Smirnov statistic and p-value of the per-draw
//     sum against the canonical N(127.49, 29.87) null,
//   - the Shannon entropy of the main-number and star histograms
//     along with their theoretical maxima,
//   - the lag-1 serial test on the per-draw sum.
//
// Output:
//   - Markdown tables on stdout.
//   - JSON dump in reports/approach_04_randomness.json.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/vhdez/euromillones/internal/analysis"
	"github.com/vhdez/euromillones/internal/db"
	"github.com/vhdez/euromillones/internal/model"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("approach_04_randomness: %v", err)
	}
}

func run() error {
	var (
		dbPath = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		outDir = flag.String("out", "reports", "directory where the JSON report is written")
		lag    = flag.Int("lag", 1, "serial-test lag (>=1)")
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

	numsChi2, starsChi2, numsP, starsP := analysis.ChiSquaredOmnibus(draws)
	ksD, ksP := analysis.KolmogorovSmirnovSum(draws)
	serChi2, serP := analysis.SerialTest(draws, *lag)

	nums, stars := analysis.NumberFrequencies(draws)
	hN := analysis.EntropyShannon(nums[:])
	hS := analysis.EntropyShannon(stars[:])
	maxHN := analysis.MaxEntropyUniform(model.MaxNumber)
	maxHS := analysis.MaxEntropyUniform(model.MaxStar)

	printRandomnessReport(os.Stdout, draws, numsChi2, starsChi2, numsP, starsP,
		ksD, ksP, hN, hS, maxHN, maxHS, serChi2, serP, *lag)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	jsonPath := filepath.Join(*outDir, "approach_04_randomness.json")
	if err := writeRandomnessJSON(jsonPath, draws, numsChi2, starsChi2, numsP, starsP,
		ksD, ksP, hN, hS, maxHN, maxHS, serChi2, serP, *lag); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "approach_04_randomness: JSON written to %s\n", jsonPath)
	return nil
}

func printRandomnessReport(out *os.File, draws []model.Draw,
	numsChi2, starsChi2, numsP, starsP float64,
	ksD, ksP float64,
	hN, hS, maxHN, maxHS float64,
	serChi2, serP float64, lag int) {
	fmt.Fprintln(out, "# Approach 04 — Randomness tests")
	fmt.Fprintf(out, "_Source: %d draws_\n\n", len(draws))

	// Omnibus chi-squared.
	fmt.Fprintln(out, "## Omnibus chi-squared (uniform null)")
	fmt.Fprintln(out, "| Population | χ² | df | p-value | verdict (α=0.05) |")
	fmt.Fprintln(out, "|---|---:|---:|---:|---|")
	fmt.Fprintf(out, "| Main numbers (1..50) | %.4f | %d | %.6f | %s |\n",
		numsChi2, model.MaxNumber-1, numsP, verdict(numsP))
	fmt.Fprintf(out, "| Stars (1..12) | %.4f | %d | %.6f | %s |\n",
		starsChi2, model.MaxStar-1, starsP, verdict(starsP))
	fmt.Fprintln(out)

	// Kolmogorov-Smirnov against the canonical normal null.
	fmt.Fprintln(out, "## Kolmogorov-Smirnov on per-draw sum")
	fmt.Fprintf(out, "_Null hypothesis: sum ~ N(%.2f, %.2f)_\n\n",
		analysis.SumMeanNormal, analysis.SumStdNormal)
	fmt.Fprintln(out, "| Statistic | Value |")
	fmt.Fprintln(out, "|---|---:|")
	fmt.Fprintf(out, "| D | %.6f |\n", ksD)
	fmt.Fprintf(out, "| p-value | %.6f |\n", ksP)
	fmt.Fprintf(out, "| verdict (α=0.05) | %s |\n", verdict(ksP))
	fmt.Fprintln(out)

	// Shannon entropy.
	fmt.Fprintln(out, "## Shannon entropy (bits)")
	fmt.Fprintln(out, "| Population | Observed H | Max H = log₂(n) | Efficiency H/Hmax |")
	fmt.Fprintln(out, "|---|---:|---:|---:|")
	fmt.Fprintf(out, "| Main numbers | %.6f | %.6f | %.6f |\n", hN, maxHN, hN/maxHN)
	fmt.Fprintf(out, "| Stars        | %.6f | %.6f | %.6f |\n", hS, maxHS, hS/maxHS)
	fmt.Fprintln(out)

	// Serial test.
	fmt.Fprintln(out, "## Serial test (autocorrelation via χ² on median-split binary)")
	fmt.Fprintf(out, "_Lag: %d, df=1, critical χ² at α=0.05 = 3.84_\n\n", lag)
	fmt.Fprintln(out, "| χ² | p-value | verdict (α=0.05) |")
	fmt.Fprintln(out, "|---:|---:|---|")
	fmt.Fprintf(out, "| %.6f | %.6f | %s |\n\n",
		serChi2, serP, verdict(serP))
}

func verdict(p float64) string {
	if math.IsNaN(p) {
		return "n/a"
	}
	if p < 0.05 {
		return "rejects H0 (non-uniform / autocorrelated)"
	}
	return "fails to reject H0"
}

type randomnessReport struct {
	Generated   string  `json:"generated_at"`
	NumDraws    int     `json:"num_draws"`
	NumChi2     float64 `json:"nums_chi2"`
	NumP        float64 `json:"nums_p_value"`
	StarChi2    float64 `json:"stars_chi2"`
	StarP       float64 `json:"stars_p_value"`
	KSD         float64 `json:"ks_D"`
	KSP         float64 `json:"ks_p_value"`
	EntropyNum  float64 `json:"entropy_numbers_bits"`
	EntropyStar float64 `json:"entropy_stars_bits"`
	MaxEntropyNum  float64 `json:"max_entropy_numbers_bits"`
	MaxEntropyStar float64 `json:"max_entropy_stars_bits"`
	SerialLag   int     `json:"serial_lag"`
	SerialChi2  float64 `json:"serial_chi2"`
	SerialP     float64 `json:"serial_p_value"`
}

func writeRandomnessJSON(path string, draws []model.Draw,
	numsChi2, starsChi2, numsP, starsP float64,
	ksD, ksP float64,
	hN, hS, maxHN, maxHS float64,
	serChi2, serP float64, lag int) error {
	rep := randomnessReport{
		Generated:       time.Now().Format(time.RFC3339),
		NumDraws:        len(draws),
		NumChi2:         numsChi2,
		NumP:            numsP,
		StarChi2:        starsChi2,
		StarP:           starsP,
		KSD:             ksD,
		KSP:             ksP,
		EntropyNum:      hN,
		EntropyStar:     hS,
		MaxEntropyNum:   maxHN,
		MaxEntropyStar:  maxHS,
		SerialLag:       lag,
		SerialChi2:      serChi2,
		SerialP:         serP,
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Command approach_06_bayesian runs the F7b "Bayesian Beta-
// Binomial" approach over the Euromillones draw corpus.
//
// It treats each draw as a Bernoulli trial for every main
// number (1..50) and every star (1..12). Under a Beta(α0, β0)
// prior the posterior for value v is Beta(α0 + successes,
// β0 + failures). The command surfaces:
//
//   - the posterior summary (mean, 95% credible interval,
//     P(θ < uniform threshold)) for every main number and star,
//   - the hottest / coldest value by posterior mean,
//   - the count of values whose entire 95% credible interval
//     sits below the uniform null -- a strict "evidence for
//     negative bias" criterion.
//
// Output:
//   - Markdown tables on stdout.
//   - JSON dump in reports/approach_06_bayesian.json.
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
		log.Fatalf("approach_06_bayesian: %v", err)
	}
}

func run() error {
	var (
		dbPath = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		outDir = flag.String("out", "reports", "directory where the JSON report is written")
		alpha0 = flag.Float64("alpha0", 1.0, "Beta prior α₀ (success pseudo-counts)")
		beta0  = flag.Float64("beta0", 1.0, "Beta prior β₀ (failure pseudo-counts)")
		topN   = flag.Int("top", 10, "how many top/bottom posteriors to surface")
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

	nums := analysis.NumberPosteriors(draws, *alpha0, *beta0)
	stars := analysis.StarPosteriors(draws, *alpha0, *beta0)

	hotN, coldN, belowN := analysis.SummarisePosteriors(nums[:], 1.0/float64(model.MaxNumber))
	hotS, coldS, belowS := analysis.SummarisePosteriors(stars[:], 1.0/float64(model.MaxStar))

	printBayesianReport(os.Stdout, draws, *alpha0, *beta0,
		nums, stars, hotN, coldN, belowN, hotS, coldS, belowS, *topN)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	jsonPath := filepath.Join(*outDir, "approach_06_bayesian.json")
	if err := writeBayesianJSON(jsonPath, draws, *alpha0, *beta0,
		nums, stars, hotN, coldN, belowN, hotS, coldS, belowS); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "approach_06_bayesian: JSON written to %s\n", jsonPath)
	return nil
}

func printBayesianReport(out *os.File, draws []model.Draw, alpha0, beta0 float64,
	nums [model.MaxNumber]analysis.Posterior,
	stars [model.MaxStar]analysis.Posterior,
	hotN, coldN analysis.Posterior, belowN int,
	hotS, coldS analysis.Posterior, belowS int,
	topN int) {
	fmt.Fprintln(out, "# Approach 06 — Bayesian Beta-Binomial analysis")
	fmt.Fprintf(out, "_Source: %d draws, prior Beta(α₀=%.2f, β₀=%.2f)_\n\n",
		len(draws), alpha0, beta0)

	// Main numbers: full table sorted by posterior mean.
	fmt.Fprintln(out, "## Main numbers — posterior summary (sorted by mean)")
	fmt.Fprintln(out, "| n | α | β | mean | 95% CI | P(θ<1/50) |")
	fmt.Fprintln(out, "|---:|---:|---:|---:|---:|---:|")
	for _, p := range orderByMean(nums[:]) {
		fmt.Fprintf(out, "| %d | %.3f | %.3f | %.5f | [%.5f, %.5f] | %.4f |\n",
			p.N, p.Alpha, p.Beta, p.Mean, p.CI95Lo, p.CI95Hi, p.PNegBias)
	}
	fmt.Fprintln(out)

	// Stars: full table.
	fmt.Fprintln(out, "## Stars — posterior summary (sorted by mean)")
	fmt.Fprintln(out, "| s | α | β | mean | 95% CI | P(θ<1/12) |")
	fmt.Fprintln(out, "|---:|---:|---:|---:|---:|---:|")
	for _, p := range orderByMean(stars[:]) {
		fmt.Fprintf(out, "| %d | %.3f | %.3f | %.5f | [%.5f, %.5f] | %.4f |\n",
			p.N, p.Alpha, p.Beta, p.Mean, p.CI95Lo, p.CI95Hi, p.PNegBias)
	}
	fmt.Fprintln(out)

	// Top / bottom highlights.
	fmt.Fprintf(out, "## Highlights — top %d by posterior mean\n\n", topN)
	fmt.Fprintln(out, "| Rank | Main number (mean) | Star (mean) |")
	fmt.Fprintln(out, "|---:|---:|---:|")
	topNums := orderByMean(nums[:])
	topStars := orderByMean(stars[:])
	for i := 0; i < topN && i < len(topNums) && i < len(topStars); i++ {
		fmt.Fprintf(out, "| %d | n=%d, mean=%.5f | s=%d, mean=%.5f |\n",
			i+1, topNums[i].N, topNums[i].Mean, topStars[i].N, topStars[i].Mean)
	}
	fmt.Fprintln(out)

	fmt.Fprintln(out, "## Summary")
	fmt.Fprintln(out, "| Metric | Main numbers | Stars |")
	fmt.Fprintln(out, "|---|---:|---:|")
	fmt.Fprintf(out, "| Hottest (max mean) | n=%d, mean=%.5f | s=%d, mean=%.5f |\n",
		hotN.N, hotN.Mean, hotS.N, hotS.Mean)
	fmt.Fprintf(out, "| Coldest (min mean) | n=%d, mean=%.5f | s=%d, mean=%.5f |\n",
		coldN.N, coldN.Mean, coldS.N, coldS.Mean)
	fmt.Fprintf(out, "| Count with CI95 < uniform null | %d / %d | %d / %d |\n",
		belowN, model.MaxNumber, belowS, model.MaxStar)
	fmt.Fprintf(out, "| Uniform null threshold | 1/50 = %.4f | 1/12 = %.4f |\n\n",
		1.0/float64(model.MaxNumber), 1.0/float64(model.MaxStar))
}

// orderByMean returns the supplied posteriors sorted by
// posterior mean descending (highest first).
func orderByMean(ps []analysis.Posterior) []analysis.Posterior {
	out := make([]analysis.Posterior, len(ps))
	copy(out, ps)
	sort.SliceStable(out, func(i, j int) bool {
		if math.IsNaN(out[i].Mean) && math.IsNaN(out[j].Mean) {
			return out[i].N < out[j].N
		}
		if math.IsNaN(out[i].Mean) {
			return false
		}
		if math.IsNaN(out[j].Mean) {
			return true
		}
		if out[i].Mean != out[j].Mean {
			return out[i].Mean > out[j].Mean
		}
		return out[i].N < out[j].N
	})
	return out
}

type bayesianReport struct {
	Generated   string                  `json:"generated_at"`
	NumDraws    int                     `json:"num_draws"`
	Alpha0      float64                 `json:"prior_alpha"`
	Beta0       float64                 `json:"prior_beta"`
	NumPosterior []analysis.Posterior   `json:"number_posteriors"`
	StarPosterior []analysis.Posterior  `json:"star_posteriors"`
	HotNum      analysis.Posterior      `json:"hottest_number"`
	ColdNum     analysis.Posterior      `json:"coldest_number"`
	HotStar     analysis.Posterior      `json:"hottest_star"`
	ColdStar    analysis.Posterior      `json:"coldest_star"`
	BelowN      int                     `json:"numbers_below_ci95"`
	BelowS      int                     `json:"stars_below_ci95"`
}

func writeBayesianJSON(path string, draws []model.Draw, alpha0, beta0 float64,
	nums [model.MaxNumber]analysis.Posterior,
	stars [model.MaxStar]analysis.Posterior,
	hotN, coldN analysis.Posterior, belowN int,
	hotS, coldS analysis.Posterior, belowS int) error {
	rep := bayesianReport{
		Generated:    time.Now().Format(time.RFC3339),
		NumDraws:     len(draws),
		Alpha0:       alpha0,
		Beta0:        beta0,
		NumPosterior: append([]analysis.Posterior(nil), nums[:]...),
		StarPosterior: append([]analysis.Posterior(nil), stars[:]...),
		HotNum:       hotN,
		ColdNum:      coldN,
		HotStar:      hotS,
		ColdStar:     coldS,
		BelowN:       belowN,
		BelowS:       belowS,
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

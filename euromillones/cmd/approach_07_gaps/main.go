// Command approach_07_gaps runs the F7a "gap analysis" approach
// over the Euromillones draw corpus.
//
// For each draw the five sorted numbers produce 4 consecutive
// gaps (b-a, c-b, d-c, e-d); the command surfaces:
//
//   - the global gap statistics (mean, std, median, q25, q75),
//   - the histogram of gap values (with binSize=5 by default),
//   - the chi-squared omnibus against a uniform null,
//   - the one-sample KS test against an exponential null,
//   - the one-sample KS test against a discrete geometric null,
//   - the lag-1 to lag-3 autocorrelation of the gap series,
//   - the per-draw range / min-gap / max-gap series,
//   - the correlation between min_gap / range and the per-draw
//     sum of the main numbers,
//   - a train/test split (default 80/20) with the per-metric
//     drift score and the list of "sustained" patterns,
//   - a head-to-head scoring of 4 generation rules (uniform,
//     cluster, spaced, empirical gaps) against the test slice
//     and against the theoretical baseline (0.5 matches).
//
// Output:
//   - Markdown tables on stdout.
//   - JSON dump in reports/approach_07_gaps.json.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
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
		log.Fatalf("approach_07_gaps: %v", err)
	}
}

func run() error {
	var (
		dbPath     = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		outDir     = flag.String("out", "reports", "directory where the JSON report is written")
		binSize    = flag.Int("bin-size", 5, "bin width for the gap histogram and chi-squared test")
		trainRatio = flag.Float64("train-ratio", 0.8, "ratio of draws used for training (rest is held out)")
		rulesIter  = flag.Int("rules-iter", 10000, "how many synthetic draws to generate per rule when scoring")
		rulesSeed  = flag.Int64("rules-seed", 42, "RNG seed for rule generation")
		topLags    = flag.Int("max-lag", 3, "maximum autocorrelation lag to report")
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

	// 1. Global gap statistics + per-draw series.
	stats := analysis.GapStatistics(draws)
	hist := analysis.GapHistogram(draws, *binSize)
	chi2, df, pChi := analysis.ChiSquaredGaps(draws, *binSize)
	dExp, pExp := analysis.KSGapsExponential(draws)
	dGeo, pGeo := analysis.KSGapsGeometric(draws)
	ranges := analysis.DrawRange(draws)
	mins := analysis.MinGapPerDraw(draws)
	maxs := analysis.MaxGapPerDraw(draws)
	corrGS := analysis.CorrelationGapVsSum(draws)
	corrRS := analysis.CorrelationRangeVsSum(draws)

	autocorrs := make([]analysis.AutocorrPoint, 0, *topLags)
	for lag := 1; lag <= *topLags; lag++ {
		autocorrs = append(autocorrs, analysis.AutocorrPoint{
			Lag:  lag,
			Rho:  analysis.AutocorrGaps(draws, lag),
		})
	}

	// 2. Train/test pattern report.
	pat := analysis.SplitGapPatterns(draws, *trainRatio)
	// Re-derive train slice so the empirical gaps rule can use it.
	splitIdx := int(math.Round(float64(len(draws)) * *trainRatio))
	if splitIdx < 1 {
		splitIdx = 1
	}
	if splitIdx > len(draws)-1 {
		splitIdx = len(draws) - 1
	}
	train := draws[:splitIdx]
	test := draws[splitIdx:]

	// 3. Generation rule scoring.
	rng := rand.New(rand.NewSource(*rulesSeed))
	rules := []analysis.NamedRule{
		analysis.UniformRule{},
		analysis.ClusterRule{},
		analysis.SpacedRule{MinGap: 5},
		analysis.EmpiricalGapsRule{Train: train, MaxStart: model.MaxNumber / 4},
	}
	baseline := analysis.BaselineMatches()
	results := make([]ruleJSON, 0, len(rules))
	for _, r := range rules {
		mean, top := analysis.ScoreRule(r, test, rng, *rulesIter)
		results = append(results, ruleJSON{
			Name:     r.Name(),
			Mean:     mean,
			Top:      top,
			Target:   len(test),
			Baseline: baseline,
		})
	}

	// 4. Render Markdown.
	printGapsReport(os.Stdout, draws, *binSize, *trainRatio, stats, hist,
		chi2, df, pChi, dExp, pExp, dGeo, pGeo,
		ranges, mins, maxs, corrGS, corrRS, autocorrs,
		pat, results, baseline)

	// 5. JSON.
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	jsonPath := filepath.Join(*outDir, "approach_07_gaps.json")
	if err := writeGapsJSON(jsonPath, draws, *binSize, *trainRatio, stats, hist,
		chi2, df, pChi, dExp, pExp, dGeo, pGeo,
		ranges, mins, maxs, corrGS, corrRS, autocorrs,
		pat, results, baseline, *rulesIter); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "approach_07_gaps: JSON written to %s\n", jsonPath)
	return nil
}

// ---------------------------------------------------------------------------
// Markdown rendering
// ---------------------------------------------------------------------------

func printGapsReport(out *os.File, draws []model.Draw, binSize int, trainRatio float64,
	stats analysis.Stats, hist []analysis.Bin,
	chi2 float64, df int, pChi float64,
	dExp, pExp, dGeo, pGeo float64,
	ranges, mins, maxs []int,
	corrGS, corrRS float64, autocorrs []analysis.AutocorrPoint,
	pat analysis.PatternReport, results []ruleJSON, baseline float64) {

	fmt.Fprintln(out, "# Approach 07 — Gap analysis")
	fmt.Fprintf(out, "_Source: %d draws, binSize=%d, trainRatio=%.2f_\n\n",
		len(draws), binSize, trainRatio)

	// 1. Global gap statistics.
	fmt.Fprintln(out, "## 1. Global gap statistics")
	fmt.Fprintln(out, "| Statistic | Value |")
	fmt.Fprintln(out, "|---|---:|")
	fmt.Fprintf(out, "| mean | %.4f |\n", stats.Mean)
	fmt.Fprintf(out, "| std (population) | %.4f |\n", stats.Std)
	fmt.Fprintf(out, "| median | %.4f |\n", stats.Median)
	fmt.Fprintf(out, "| q25 | %.4f |\n", stats.Q25)
	fmt.Fprintf(out, "| q75 | %.4f |\n", stats.Q75)
	fmt.Fprintf(out, "| min | %d |\n", int(stats.Min))
	fmt.Fprintf(out, "| max | %d |\n\n", int(stats.Max))

	// 2. Histogram.
	fmt.Fprintln(out, "## 2. Gap histogram")
	fmt.Fprintln(out, "| Bin | Range | Count |")
	fmt.Fprintln(out, "|---:|---|---:|")
	for _, b := range hist {
		rng := fmt.Sprintf("[%d, %d]", b.Lo, b.Hi)
		if b.Hi < 0 {
			rng = fmt.Sprintf("[%d, +∞)", b.Lo)
		}
		fmt.Fprintf(out, "| %d | %s | %d |\n", b.Lo, rng, b.Count)
	}
	fmt.Fprintln(out)

	// 3. Inferential tests.
	fmt.Fprintln(out, "## 3. Inferential tests")
	fmt.Fprintln(out, "| Test | Statistic | df / lag | p-value |")
	fmt.Fprintln(out, "|---|---:|---:|---:|")
	fmt.Fprintf(out, "| χ² omnibus (uniform) | %.4f | %d | %.4f |\n", chi2, df, pChi)
	fmt.Fprintf(out, "| KS vs Exp(mean) | D=%.4f | — | %.4f |\n", dExp, pExp)
	fmt.Fprintf(out, "| KS vs Geometric(p=1/mean) | D=%.4f | — | %.4f |\n", dGeo, pGeo)
	fmt.Fprintln(out)

	// 4. Autocorrelation.
	fmt.Fprintln(out, "## 4. Gap autocorrelation (per-draw)")
	fmt.Fprintln(out, "| Lag | ρ |")
	fmt.Fprintln(out, "|---:|---:|")
	for _, a := range autocorrs {
		fmt.Fprintf(out, "| %d | %.4f |\n", a.Lag, a.Rho)
	}
	fmt.Fprintln(out)

	// 5. Correlations.
	fmt.Fprintln(out, "## 5. Correlations")
	fmt.Fprintln(out, "| Pair | Pearson ρ |")
	fmt.Fprintln(out, "|---|---:|")
	fmt.Fprintf(out, "| min_gap vs sum | %.4f |\n", corrGS)
	fmt.Fprintf(out, "| range vs sum | %.4f |\n\n", corrRS)

	// 6. Train/test pattern drift.
	fmt.Fprintf(out, "## 6. Train/test pattern drift (train=%d, test=%d)\n\n",
		pat.TrainSize, pat.TestSize)
	fmt.Fprintln(out, "| Metric | Train | Test | Std | Drift |")
	fmt.Fprintln(out, "|---|---:|---:|---:|---:|")
	for _, d := range pat.Drifts {
		fmt.Fprintf(out, "| %s | %.4f | %.4f | %.4f | %.4f |\n",
			d.Name, d.Train, d.Test, d.Std, d.Score)
	}
	fmt.Fprintf(out, "\nDriftScore (mean) = %.4f — Sustained patterns: %v\n\n",
		pat.DriftScore, pat.Sustained)

	// 7. Generation rules scoring.
	fmt.Fprintln(out, "## 7. Generation rules scoring")
	fmt.Fprintf(out, "_Theoretical baseline: %.4f matches per draw_\n\n", baseline)
	fmt.Fprintln(out, "| Rule | Mean matches | Top match | Target size |")
	fmt.Fprintln(out, "|---|---:|---:|---:|")
	for _, r := range results {
		fmt.Fprintf(out, "| %s | %.4f | %.0f | %d |\n",
			r.Name, r.Mean, r.Top, r.Target)
	}
	fmt.Fprintln(out)
}

// ---------------------------------------------------------------------------
// JSON rendering
// ---------------------------------------------------------------------------

type gapsReport struct {
	Generated   string                 `json:"generated_at"`
	NumDraws    int                    `json:"num_draws"`
	BinSize     int                    `json:"bin_size"`
	TrainRatio  float64                `json:"train_ratio"`
	Stats       analysis.Stats         `json:"gap_statistics"`
	Histogram   []analysis.Bin         `json:"histogram"`
	ChiSquared  struct {
		Stat   float64 `json:"chi2"`
		DF     int     `json:"df"`
		PValue float64 `json:"p_value"`
	} `json:"chi_squared"`
	KSExponential struct {
		D      float64 `json:"D"`
		PValue float64 `json:"p_value"`
	} `json:"ks_exponential"`
	KSGeometric struct {
		D      float64 `json:"D"`
		PValue float64 `json:"p_value"`
	} `json:"ks_geometric"`
	Autocorrs     []analysis.AutocorrPoint `json:"autocorrs"`
	CorrelationGS float64                  `json:"corr_min_gap_vs_sum"`
	CorrelationRS float64                  `json:"corr_range_vs_sum"`
	PerDraw       struct {
		Range []int `json:"range"`
		Min   []int `json:"min_gap"`
		Max   []int `json:"max_gap"`
	} `json:"per_draw_series"`
	Pattern       analysis.PatternReport `json:"pattern_report"`
	Rules         []ruleJSON             `json:"rules"`
	RulesIter     int                    `json:"rules_iter"`
	BaselineMatch float64                `json:"baseline_matches"`
}

type ruleJSON struct {
	Name     string  `json:"name"`
	Mean     float64 `json:"mean_matches"`
	Top      float64 `json:"top_matches"`
	Target   int     `json:"target_size"`
	Baseline float64 `json:"baseline_matches"`
}

func writeGapsJSON(path string, draws []model.Draw, binSize int, trainRatio float64,
	stats analysis.Stats, hist []analysis.Bin,
	chi2 float64, df int, pChi float64,
	dExp, pExp, dGeo, pGeo float64,
	ranges, mins, maxs []int,
	corrGS, corrRS float64, autocorrs []analysis.AutocorrPoint,
	pat analysis.PatternReport, results []ruleJSON, baseline float64, rulesIter int) error {

	rep := gapsReport{
		Generated:     time.Now().Format(time.RFC3339),
		NumDraws:      len(draws),
		BinSize:       binSize,
		TrainRatio:    trainRatio,
		Stats:         stats,
		Histogram:     hist,
		Autocorrs:     autocorrs,
		CorrelationGS: corrGS,
		CorrelationRS: corrRS,
		Pattern:       pat,
		RulesIter:     rulesIter,
		BaselineMatch: baseline,
	}
	rep.ChiSquared.Stat = chi2
	rep.ChiSquared.DF = df
	rep.ChiSquared.PValue = pChi
	rep.KSExponential.D = dExp
	rep.KSExponential.PValue = pExp
	rep.KSGeometric.D = dGeo
	rep.KSGeometric.PValue = pGeo
	rep.PerDraw.Range = ranges
	rep.PerDraw.Min = mins
	rep.PerDraw.Max = maxs

	// Sort autocorrs deterministically.
	sort.SliceStable(autocorrs, func(i, j int) bool { return autocorrs[i].Lag < autocorrs[j].Lag })

	rules := make([]ruleJSON, 0, len(results))
	for _, r := range results {
		rules = append(rules, ruleJSON{
			Name:     r.Name,
			Mean:     r.Mean,
			Top:      r.Top,
			Target:   r.Target,
			Baseline: r.Baseline,
		})
	}
	rep.Rules = rules

	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

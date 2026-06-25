// Package analysis: train/test gap-pattern drift diagnostics.
//
// This file holds the F7a "gaps back-test" block. The question
// is whether the gap patterns observed in the chronological
// training slice are sustained in the held-out test slice.
//
// The approach is intentionally simple:
//
//   1. Extract a per-slice "pattern fingerprint" composed of
//      summary statistics (mean gap, std gap, small-gap
//      frequency, etc.).
//   2. Compute the per-statistic drift: |train - test| / std.
//   3. Aggregate the per-statistic drifts into a single
//      DriftScore and surface the metric names whose drift
//      stays below 1.0 (i.e. test did not differ from train
//      by more than one pooled standard deviation).
//
// As with every other file in the package the functions are
// pure: they consume []model.Draw (already split via
// SplitTrainTest) and return aggregates, with no I/O and no
// global state.
package analysis

import (
	"math"

	"github.com/vhdez/euromillones/internal/model"
)

// GapPatternMetrics is the per-slice fingerprint of the gap
// distribution used by SplitGapPatterns.
//
//	MeanGap          = arithmetic mean of all gaps in the slice
//	StdGap           = population standard deviation
//	SmallGapFreq     = fraction of draws with at least one
//	                   gap <= SmallGapThreshold (5)
//	MinGapMean       = mean of the per-draw minimum gap
//	MaxGapMean       = mean of the per-draw maximum gap
//	RangeMean        = mean of the per-draw range (max - min)
//	AutocorrLag1     = AutocorrGaps(slice, 1)
type GapPatternMetrics struct {
	MeanGap      float64
	StdGap       float64
	SmallGapFreq float64
	MinGapMean   float64
	MaxGapMean   float64
	RangeMean    float64
	AutocorrLag1 float64
}

// GapMetricDrift is the per-metric comparison between train and
// test. Score = |train - test| / std. A score <= 1 means the
// test value sits within one standard deviation of the train
// value (i.e. the metric "survived" the hold-out).
type GapMetricDrift struct {
	Name  string
	Train float64
	Test  float64
	Std   float64
	Score float64
}

// PatternReport summarises the result of a single train/test
// split applied to the gap patterns.
//
//	TrainStats  = pattern fingerprint of the training slice
//	TestStats   = pattern fingerprint of the held-out test slice
//	Drifts      = per-metric drift (see GapMetricDrift)
//	DriftScore  = mean of the per-metric drift scores
//	Sustained   = names of the metrics whose drift score is <= 1
type PatternReport struct {
	TrainSize  int
	TestSize   int
	TrainStats GapPatternMetrics
	TestStats  GapPatternMetrics
	Drifts     []GapMetricDrift
	DriftScore float64
	Sustained  []string
}

// SmallGapThreshold is the cut-off used by SmallGapFrequency
// inside GapPatternMetrics. Gaps of length <= this threshold
// are considered "small" (a heuristic for "consecutive or near-
// consecutive numbers" inside a draw).
const SmallGapThreshold = 5

// computeGapMetrics returns the per-slice fingerprint used by
// SplitGapPatterns. It is unexported because callers should go
// through SplitGapPatterns to get a complete report.
func computeGapMetrics(draws []model.Draw) GapPatternMetrics {
	if len(draws) == 0 {
		return GapPatternMetrics{}
	}
	st := GapStatistics(draws)
	mins := MinGapPerDraw(draws)
	maxs := MaxGapPerDraw(draws)
	rng := DrawRange(draws)
	var minSum, maxSum, rngSum float64
	for _, v := range mins {
		minSum += float64(v)
	}
	for _, v := range maxs {
		maxSum += float64(v)
	}
	for _, v := range rng {
		rngSum += float64(v)
	}
	n := float64(len(draws))
	return GapPatternMetrics{
		MeanGap:      st.Mean,
		StdGap:       st.Std,
		SmallGapFreq: SmallGapFrequency(draws, SmallGapThreshold),
		MinGapMean:   minSum / n,
		MaxGapMean:   maxSum / n,
		RangeMean:    rngSum / n,
		AutocorrLag1: AutocorrGaps(draws, 1),
	}
}

// driftScore computes |a - b| / std. If std is non-positive
// the metric is treated as perfectly stable (score = 0).
func driftScore(a, b, std float64) float64 {
	if std <= 0 || math.IsNaN(std) {
		return 0
	}
	return math.Abs(a-b) / std
}

// SplitGapPatterns splits draws via SplitTrainTest(trainRatio),
// computes the gap-pattern fingerprint on each slice, and
// returns a PatternReport with the per-metric drifts, the
// aggregate DriftScore (mean of the per-metric scores) and
// the list of metrics whose drift is <= 1 (i.e. test did not
// differ from train by more than one standard deviation).
//
// trainRatio is forwarded to SplitTrainTest so callers can use
// the canonical 0.8 split or any other ratio.
//
// Edge cases:
//   - len(draws) == 0    -> zero-value report
//   - one slice is empty -> report with NaN-free drifts
func SplitGapPatterns(draws []model.Draw, trainRatio float64) PatternReport {
	if len(draws) == 0 {
		return PatternReport{}
	}
	train, test := SplitTrainTest(draws, trainRatio)
	tr := computeGapMetrics(train)
	te := computeGapMetrics(test)
	pairs := []struct {
		name           string
		t, x, std      float64
	}{
		{"mean_gap", tr.MeanGap, te.MeanGap, math.Max(tr.StdGap, 1)},
		{"std_gap", tr.StdGap, te.StdGap, math.Max(tr.StdGap, 1)},
		{"small_gap_freq", tr.SmallGapFreq, te.SmallGapFreq, 0.1},
		{"min_gap_mean", tr.MinGapMean, te.MinGapMean, 1.0},
		{"max_gap_mean", tr.MaxGapMean, te.MaxGapMean, 2.0},
		{"range_mean", tr.RangeMean, te.RangeMean, 3.0},
		{"autocorr_lag1", tr.AutocorrLag1, te.AutocorrLag1, 0.1},
	}
	drifts := make([]GapMetricDrift, 0, len(pairs))
	var sum float64
	sustained := make([]string, 0, len(pairs))
	for _, p := range pairs {
		score := driftScore(p.t, p.x, p.std)
		drifts = append(drifts, GapMetricDrift{
			Name:  p.name,
			Train: p.t,
			Test:  p.x,
			Std:   p.std,
			Score: score,
		})
		sum += score
		if score <= 1 {
			sustained = append(sustained, p.name)
		}
	}
	score := 0.0
	if len(pairs) > 0 {
		score = sum / float64(len(pairs))
	}
	return PatternReport{
		TrainSize:  len(train),
		TestSize:   len(test),
		TrainStats: tr,
		TestStats:  te,
		Drifts:     drifts,
		DriftScore: score,
		Sustained:  sustained,
	}
}

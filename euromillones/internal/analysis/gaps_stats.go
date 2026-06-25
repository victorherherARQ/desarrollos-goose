// Package analysis: inferential statistics on gap distributions.
//
// This file holds the F7a "gaps statistical tests" block. It
// complements gaps.go (pure descriptive primitives) with five
// classical goodness-of-fit / dependence tests applied to the
// 4-per-draw gap sample:
//
//   - ChiSquaredGaps: omnibus chi-squared of the binned gap
//     histogram against a uniform null on [0, 50).
//   - KSGapsExponential: one-sample KS test of the gap
//     distribution against Exp(rate = 1/mean_gap).
//   - KSGapsGeometric: one-sample KS test against the discrete
//     Geometric(1 / (1 + mean_gap)) distribution (a simple
//     discrete null on positive integers).
//   - AutocorrGaps: Pearson autocorrelation between the per-
//     draw gap series at lag k, averaged across gaps inside
//     each draw.
//   - SmallGapFrequency: fraction of draws that contain at
//     least one gap <= threshold.
//   - CorrelationGapVsSum / CorrelationRangeVsSum: Pearson
//     correlation between (min_gap | range) and the per-draw
//     sum of the five main numbers.
//
// As in every other file in this package the functions are
// pure: they consume []model.Draw and return aggregates, with
// no I/O and no global state.
package analysis

import (
	"math"

	"github.com/vhdez/euromillones/internal/model"
	"github.com/vhdez/euromillones/internal/statistics"
)

// ChiSquaredGaps bins the corpus gap sample into bins of width
// binSize and computes the Pearson chi-squared of the binned
// distribution against a uniform null on the bin range.
//
// The histogram has MaxNumber/binSize bins (so e.g. binSize=5
// produces 10 bins covering [0, 4], [5, 9], ..., [45, ∞));
// we drop the open-ended last bin because its expected
// count under a uniform null on [0, MaxNumber) is
// indeterminate, and we compare the remaining MaxNumber/
// binSize - 1 closed bins.
//
// Returns:
//   - chi2     : Pearson chi-squared statistic
//   - df       : degrees of freedom = (closed bins) - 1
//   - pValue   : upper-tail chi-squared p-value
//
// Edge cases:
//   - len(draws) == 0 or binSize <= 0   -> (0, 0, 1)
//   - closedBins <= 1                    -> (0, 0, 1)
//   - any expected cell <= 0             -> (0, 0, 1)
func ChiSquaredGaps(draws []model.Draw, binSize int) (chi2 float64, df int, pValue float64) {
	if len(draws) == 0 || binSize <= 0 {
		return 0, 0, 1
	}
	bins := GapHistogram(draws, binSize)
	if len(bins) < 2 {
		return 0, 0, 1
	}
	// Drop the open-ended last bin so its (undefined) expected
	// count does not poison the chi-squared.
	closed := bins[:len(bins)-1]
	total := 0
	for _, b := range closed {
		total += b.Count
	}
	if total == 0 {
		return 0, 0, 1
	}
	closedBins := len(closed)
	expected := float64(total) / float64(closedBins)
	if expected <= 0 {
		return 0, 0, 1
	}
	for _, b := range closed {
		d := float64(b.Count) - expected
		chi2 += d * d / expected
	}
	df = closedBins - 1
	if df < 1 {
		return 0, 0, 1
	}
	pValue = statistics.PValueChiSquared(chi2, df)
	if math.IsNaN(pValue) {
		pValue = 1
	}
	return chi2, df, pValue
}

// KSGapsExponential runs a one-sample Kolmogorov-Smirnov test
// comparing the empirical gap distribution to an exponential
// null with rate λ = 1 / mean_gap.
//
// Returns (D, pValue).
//
// Edge case: when the corpus is empty or has zero variance
// (which only happens if every draw has the same numbers),
// the function returns (0, 1).
func KSGapsExponential(draws []model.Draw) (D, pValue float64) {
	all := AllGaps(draws)
	if len(all) == 0 {
		return 0, 1
	}
	var sum float64
	for _, g := range all {
		sum += float64(g)
	}
	mean := sum / float64(len(all))
	if mean <= 0 {
		return 0, 1
	}
	sample := make([]float64, len(all))
	for i, g := range all {
		sample[i] = float64(g)
	}
	cdf := func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		return 1 - math.Exp(-x/mean)
	}
	return statistics.KSTest(sample, cdf)
}

// KSGapsGeometric runs a one-sample Kolmogorov-Smirnov test
// comparing the empirical gap distribution to the discrete
// Geometric(p) null on {1, 2, 3, ...} (number of trials until
// first success inclusive), with p chosen so the geometric mean
// matches the empirical mean:
//
//	E[X] = 1/p   =>   p = 1 / mean_gap
//
// (clamped to [1e-6, 1-1e-6] to keep the CDF well-defined).
//
// Returns (D, pValue).
//
// Edge case: empty corpus or non-positive mean -> (0, 1).
func KSGapsGeometric(draws []model.Draw) (D, pValue float64) {
	all := AllGaps(draws)
	if len(all) == 0 {
		return 0, 1
	}
	var sum float64
	for _, g := range all {
		sum += float64(g)
	}
	mean := sum / float64(len(all))
	if mean <= 0 {
		return 0, 1
	}
	p := 1.0 / mean
	if p < 1e-6 {
		p = 1e-6
	}
	if p > 1-1e-6 {
		p = 1 - 1e-6
	}
	sample := make([]float64, len(all))
	for i, g := range all {
		sample[i] = float64(g)
	}
	// Geometric(p) CDF on {1, 2, ...}: F(k) = 1 - (1-p)^k
	cdf := func(x float64) float64 {
		k := math.Floor(x)
		if k < 1 {
			return 0
		}
		return 1 - math.Pow(1-p, k)
	}
	return statistics.KSTest(sample, cdf)
}

// AutocorrGaps computes the Pearson autocorrelation between
// gap_i and gap_{i+lag} inside the per-draw gap sequence,
// averaged across the corpus.
//
// For lag = 0 the result is 1 (autocorrelation of a series
// with itself). For lag >= GapsPerDraw the per-draw pair set
// is empty and the function returns 0.
//
// Edge case: empty corpus -> 0.
func AutocorrGaps(draws []model.Draw, lag int) float64 {
	if len(draws) == 0 || lag < 0 {
		return 0
	}
	if lag >= GapsPerDraw {
		return 0
	}
	if lag == 0 {
		return 1
	}
	// Gather paired samples (gap_i, gap_{i+lag}) from every draw.
	var xs, ys []float64
	for _, d := range draws {
		g := ComputeGaps(d)
		if len(g) <= lag {
			continue
		}
		for i := 0; i+lag < len(g); i++ {
			xs = append(xs, float64(g[i]))
			ys = append(ys, float64(g[i+lag]))
		}
	}
	if len(xs) < 2 {
		return 0
	}
	return pearson(xs, ys)
}

// AutocorrPoint is one entry in the per-lag autocorrelation
// series reported by the F7a CLI.
//
//	Lag = the lag (1, 2, 3, ...)
//	Rho = Pearson correlation between gap_i and gap_{i+Lag}
//	      inside the per-draw gap sequence, pooled across draws
type AutocorrPoint struct {
	Lag int     `json:"lag"`
	Rho float64 `json:"rho"`
}

// pearson returns the Pearson correlation coefficient between
// two equally-sized samples. Caller must ensure len(xs) >= 2;
// the function returns 0 on degenerate input (zero variance in
// either sample).
func pearson(xs, ys []float64) float64 {
	if len(xs) != len(ys) || len(xs) < 2 {
		return 0
	}
	var sx, sy float64
	for i := range xs {
		sx += xs[i]
		sy += ys[i]
	}
	mx := sx / float64(len(xs))
	my := sy / float64(len(ys))
	var num, dx2, dy2 float64
	for i := range xs {
		dx := xs[i] - mx
		dy := ys[i] - my
		num += dx * dy
		dx2 += dx * dx
		dy2 += dy * dy
	}
	if dx2 == 0 || dy2 == 0 {
		return 0
	}
	return num / math.Sqrt(dx2*dy2)
}

// SmallGapFrequency returns the fraction of draws that contain
// at least one gap <= threshold (>= 0).
//
// For an empty corpus the function returns 0.
func SmallGapFrequency(draws []model.Draw, threshold int) float64 {
	if len(draws) == 0 || threshold < 0 {
		return 0
	}
	hits := 0
	for _, d := range draws {
		for _, g := range ComputeGaps(d) {
			if g <= threshold {
				hits++
				break
			}
		}
	}
	return float64(hits) / float64(len(draws))
}

// CorrelationGapVsSum returns the Pearson correlation between
// the per-draw min_gap and the per-draw sum of the five main
// numbers.
//
// Returns 0 on empty or degenerate input.
func CorrelationGapVsSum(draws []model.Draw) float64 {
	if len(draws) < 2 {
		return 0
	}
	mins := MinGapPerDraw(draws)
	sums := make([]float64, len(draws))
	for i, d := range draws {
		var s float64
		for _, n := range d.Numbers() {
			s += float64(n)
		}
		sums[i] = s
	}
	minsF := make([]float64, len(mins))
	for i, v := range mins {
		minsF[i] = float64(v)
	}
	return pearson(minsF, sums)
}

// CorrelationRangeVsSum returns the Pearson correlation between
// the per-draw range (max - min) and the per-draw sum of the
// five main numbers.
//
// Returns 0 on empty or degenerate input.
func CorrelationRangeVsSum(draws []model.Draw) float64 {
	if len(draws) < 2 {
		return 0
	}
	rng := DrawRange(draws)
	sums := make([]float64, len(draws))
	for i, d := range draws {
		var s float64
		for _, n := range d.Numbers() {
			s += float64(n)
		}
		sums[i] = s
	}
	rngF := make([]float64, len(rng))
	for i, v := range rng {
		rngF[i] = float64(v)
	}
	return pearson(rngF, sums)
}

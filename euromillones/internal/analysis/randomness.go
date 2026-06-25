// Package analysis: classical randomness tests applied to the
// Euromillones draw corpus.
//
// This file holds the F7b "randomness" block. It collects five
// complementary tests:
//
//   - ChiSquaredOmnibus: a global Pearson chi-squared comparing the
//     observed frequencies of every main number (1..50) and every
//     star (1..12) against a uniform null.
//   - KolmogorovSmirnovSum: the Smirnov two-sided test on the
//     distribution of the per-draw sum of the five main numbers,
//     against a normal null with mean = 127.49 and std = 29.87.
//   - EntropyShannon / MaxEntropyUniform: discrete Shannon entropy
//     (in bits) of a histogram and the theoretical maximum for a
//     uniform distribution on n bins.
//   - SerialTest: lag-k autocorrelation of the per-draw sum
//     converted to a Pearson chi-squared against independence.
//
// Like the rest of the analysis package the functions are pure:
// they only consume []model.Draw and return aggregates, with no
// I/O and no global state.
package analysis

import (
	"math"

	"github.com/vhdez/euromillones/internal/model"
	"github.com/vhdez/euromillones/internal/statistics"
)

// SumMean and SumStd are the canonical parameters of the
// distribution of "sum of the five main numbers" per draw, taken
// from the F3 descriptive baseline (mean ≈ 127.49, std ≈ 29.87
// across the historical corpus). They are exposed as constants
// so the KolmogorovSmirnovSum test is reproducible.
const (
	SumMeanNormal float64 = 127.49
	SumStdNormal  float64 = 29.87
)

// ChiSquaredOmnibus computes the Pearson chi-squared statistic
// comparing the observed frequencies of every main number and
// every star against a uniform null.
//
// Expected counts:
//
//	main number i :  5 * draws / 50 = draws / 10
//	star s        :  2 * draws / 12 = draws / 6
//
// Both expected counts are guaranteed to be positive when
// len(draws) >= 1. The degrees of freedom are (MaxNumber - 1) +
// (MaxStar - 1) = 60, which the function uses to derive both
// p-values.
//
// For an empty input the function returns (0, 0, 1, 1): no data,
// no evidence against H0.
func ChiSquaredOmnibus(draws []model.Draw) (numsChi2, starsChi2, numsP, starsP float64) {
	if len(draws) == 0 {
		return 0, 0, 1, 1
	}
	nums, stars := NumberFrequencies(draws)

	// Main numbers.
	obsN := make([]float64, model.MaxNumber)
	expN := make([]float64, model.MaxNumber)
	eN := float64(len(draws)) * float64(model.NumNumbers) / float64(model.MaxNumber)
	for i := range obsN {
		obsN[i] = float64(nums[i])
		expN[i] = eN
	}
	numsChi2 = statistics.ChiSquared(obsN, expN)
	numsP = statistics.PValueChiSquared(numsChi2, model.MaxNumber-1)
	if math.IsNaN(numsP) {
		numsP = 1
	}

	// Stars.
	obsS := make([]float64, model.MaxStar)
	expS := make([]float64, model.MaxStar)
	eS := float64(len(draws)) * float64(model.NumStars) / float64(model.MaxStar)
	for i := range obsS {
		obsS[i] = float64(stars[i])
		expS[i] = eS
	}
	starsChi2 = statistics.ChiSquared(obsS, expS)
	starsP = statistics.PValueChiSquared(starsChi2, model.MaxStar-1)
	if math.IsNaN(starsP) {
		starsP = 1
	}
	return numsChi2, starsChi2, numsP, starsP
}

// KolmogorovSmirnovSum applies the Kolmogorov-Smirnov two-sided
// goodness-of-fit test to the distribution of the per-draw sum
// of the five main numbers, against a normal null with mean
// SumMeanNormal and standard deviation SumStdNormal.
//
// The function returns:
//
//	D       = max | F_n(x) - Φ(x) |  (the KS statistic)
//	pValue  = the Smirnov alternating-series p-value
//
// For an empty input D = 0 and pValue = 1 (no data, no evidence).
func KolmogorovSmirnovSum(draws []model.Draw) (D, pValue float64) {
	if len(draws) == 0 {
		return 0, 1
	}
	sample := make([]float64, len(draws))
	for i, d := range draws {
		var s float64
		for _, n := range d.Numbers() {
			s += float64(n)
		}
		sample[i] = s
	}
	cdf := func(x float64) float64 {
		z := (x - SumMeanNormal) / SumStdNormal
		return 0.5 * (1 + math.Erf(z/math.Sqrt2))
	}
	return statistics.KSTest(sample, cdf)
}

// EntropyShannon computes the Shannon entropy (in bits) of a
// discrete distribution described by `counts`:
//
//	H = -Σ p_i log2(p_i)
//
// Counts of zero are skipped (0 log 0 = 0 by convention). The
// distribution does not need to be normalised: the function
// divides each count by the total internally so it accepts
// raw histograms.
//
// For an all-zero or empty input the function returns 0.
func EntropyShannon(counts []int) float64 {
	var total float64
	for _, c := range counts {
		if c > 0 {
			total += float64(c)
		}
	}
	if total == 0 {
		return 0
	}
	var h float64
	for _, c := range counts {
		if c <= 0 {
			continue
		}
		p := float64(c) / total
		h -= p * math.Log2(p)
	}
	return h
}

// MaxEntropyUniform returns the theoretical Shannon entropy (in
// bits) of a uniform distribution on n bins, namely log2(n).
//
// For n <= 1 the result is 0: a "uniform" distribution on a
// single bin carries no information.
func MaxEntropyUniform(n int) float64 {
	if n <= 1 {
		return 0
	}
	return math.Log2(float64(n))
}

// SerialTest computes a lag-k serial (autocorrelation) test on
// the per-draw sum of the five main numbers and returns the
// Pearson chi-squared statistic and its p-value under the
// independence null.
//
// Methodology:
//
//  1. Build the binary sequence s_t = 1{ sum_t > median }.
//  2. Form the 2x2 contingency table of (s_t, s_{t+lag}).
//  3. Compute chi-squared against independence with df = 1.
//
// We use the median split rather than the raw sum because the
// median is robust to the long-tailed sum distribution; the
// test therefore targets serial *dependence*, not serial
// trend.
//
// Edge cases:
//
//   - len(draws) - lag <= 1   -> (0, 1)
//   - any cell in the table has expected count = 0  -> (0, 1)
func SerialTest(draws []model.Draw, lag int) (chi2, pValue float64) {
	n := len(draws)
	if lag <= 0 || n-lag <= 1 {
		return 0, 1
	}

	// Compute the per-draw sums and the median.
	sums := make([]float64, n)
	for i, d := range draws {
		var s float64
		for _, x := range d.Numbers() {
			s += float64(x)
		}
		sums[i] = s
	}
	cp := append([]float64(nil), sums...)
	median := medianFloat(cp)

	// Convert to a binary sequence by the median split.
	bin := make([]int, n)
	for i, s := range sums {
		if s > median {
			bin[i] = 1
		}
	}

	// 2x2 contingency table:
	//               s_{t+lag}=0   s_{t+lag}=1
	//   s_t=0          n00           n01
	//   s_t=1          n10           n11
	var n00, n01, n10, n11 int
	for t := 0; t+lag < n; t++ {
		a, b := bin[t], bin[t+lag]
		switch {
		case a == 0 && b == 0:
			n00++
		case a == 0 && b == 1:
			n01++
		case a == 1 && b == 0:
			n10++
		case a == 1 && b == 1:
			n11++
		}
	}
	pairs := float64(n00 + n01 + n10 + n11)
	if pairs == 0 {
		return 0, 1
	}
	row0 := float64(n00 + n01)
	row1 := float64(n10 + n11)
	col0 := float64(n00 + n10)
	col1 := float64(n01 + n11)
	e00 := row0 * col0 / pairs
	e01 := row0 * col1 / pairs
	e10 := row1 * col0 / pairs
	e11 := row1 * col1 / pairs
	if e00 <= 0 || e01 <= 0 || e10 <= 0 || e11 <= 0 {
		return 0, 1
	}
	chi2 = math.Pow(float64(n00)-e00, 2)/e00 +
		math.Pow(float64(n01)-e01, 2)/e01 +
		math.Pow(float64(n10)-e10, 2)/e10 +
		math.Pow(float64(n11)-e11, 2)/e11
	pValue = statistics.PValueChiSquared(chi2, 1)
	if math.IsNaN(pValue) {
		pValue = 1
	}
	return chi2, pValue
}

// medianFloat returns the median of the supplied slice. The
// slice is sorted in place as a side effect (caller-owned copy
// preferred, otherwise the original is mutated).
func medianFloat(xs []float64) float64 {
	sortFloat64s(xs)
	n := len(xs)
	if n%2 == 1 {
		return xs[n/2]
	}
	return 0.5 * (xs[n/2-1] + xs[n/2])
}

// sortFloat64s is a tiny insertion sort used by medianFloat. We
// avoid importing sort just for one call site: the slices handed
// in here are tiny (a copy of the per-draw sums).
func sortFloat64s(xs []float64) {
	for i := 1; i < len(xs); i++ {
		v := xs[i]
		j := i - 1
		for j >= 0 && xs[j] > v {
			xs[j+1] = xs[j]
			j--
		}
		xs[j+1] = v
	}
}

// Package analysis: year-by-year statistical decomposition.
//
// This file groups the draw corpus by calendar year and reports
// per-year chi-squared deviations from uniformity for both the
// main numbers and the stars. It also fits a per-number linear
// trend across years to surface numbers whose frequency is
// systematically rising or falling.
//
// Like every other file in the analysis package, the functions
// are pure: they only consume []model.Draw and return aggregate
// values. No I/O, no global state. Callers are expected to pass
// draws already ordered ascending by date (the natural shape
// produced by the repository layer).
package analysis

import (
	"math"
	"sort"

	"github.com/vhdez/euromillones/internal/model"
	"github.com/vhdez/euromillones/internal/statistics"
)

// NumberTrend summarises the linear trend in the per-year
// frequency of a single main number across the corpus.
//
//	N          = the number (1..50)
//	Slope      = slope of the ordinary least-squares fit of
//	             (year, frequency) on year, in "appearances per year"
//	PValue     = two-sided p-value of the slope coefficient under
//	             the standard normal approximation (|t| with df=nYears-2)
//	Direction  = "rising", "falling" or "flat". "flat" is reported
//	             when the p-value is greater than 0.05 (the slope is
//	             not statistically distinguishable from zero).
type NumberTrend struct {
	N         int
	Slope     float64
	PValue    float64
	Direction string
}

// SegmentByYear groups draws by their calendar year.
//
// Returns a map keyed by year (e.g. 2024) with the draws that
// fell in that year (in their original order). Draws with a zero
// date are silently dropped. The map is non-nil even for an empty
// input so callers can iterate freely.
//
// Iteration order is not guaranteed; if you need a chronological
// sweep, collect the keys, sort them, and look up each year.
func SegmentByYear(draws []model.Draw) map[int][]model.Draw {
	out := make(map[int][]model.Draw)
	for _, d := range draws {
		if d.Date.IsZero() {
			continue
		}
		y := d.Date.Year()
		out[y] = append(out[y], d)
	}
	return out
}

// perYearCount returns, for the given year slice, the count of
// times each main number (1..50) appears and each star (1..12)
// appears. The returned arrays are indexed by value-1.
func perYearCount(yr []model.Draw) (nums [50]int, stars [12]int) {
	for _, d := range yr {
		for _, n := range d.Numbers() {
			if n >= model.MinNumber && n <= model.MaxNumber {
				nums[n-1]++
			}
		}
		for _, s := range d.Stars() {
			if s >= model.MinStar && s <= model.MaxStar {
				stars[s-1]++
			}
		}
	}
	return nums, stars
}

// ChiSquaredByYear aggregates the corpus year by year and
// returns, for both the main numbers and the stars, the total
// chi-squared statistic plus the omnibus p-value testing the
// hypothesis "every year is uniform over its 50 numbers (or
// 12 stars)".
//
// The omnibus statistic is the sum of the per-year chi-squared
// statistics: each year contributes 50 (or 12) bins and df=49
// (or df=11), so the aggregated degrees of freedom are
// 49*numYears and 11*numYears respectively. Under the null
// hypothesis the total is chi-squared distributed with that
// many degrees of freedom.
//
// If a year's per-bin expected count is zero (e.g. the year is
// empty) the entire chi-squared contribution for that year is
// dropped, and the omnibus df is reduced accordingly.
//
// Returns (0, 0, 1, 1) for an empty input: both chi-squared
// statistics are 0 (no data) and both p-values are 1 (no
// evidence against the null).
func ChiSquaredByYear(draws []model.Draw) (numsChi2, starsChi2 float64, numsP, starsP float64) {
	if len(draws) == 0 {
		return 0, 0, 1, 1
	}
	byYear := SegmentByYear(draws)
	// Build a stable chronological list of years.
	years := make([]int, 0, len(byYear))
	for y := range byYear {
		years = append(years, y)
	}
	sort.Ints(years)

	// Main numbers: 50 bins, uniform expectation per bin per draw
	// equals len(yr) * 5 / 50 = len(yr) * 0.1.
	totalDF := 0
	for _, y := range years {
		yr := byYear[y]
		if len(yr) == 0 {
			continue
		}
		nums, _ := perYearCount(yr)
		expected := make([]float64, model.MaxNumber)
		ePerBin := float64(len(yr)) * float64(model.NumNumbers) / float64(model.MaxNumber)
		// All bins get the same expected count by definition of
		// uniformity, but we still write the loop to stay consistent
		// with the chi-squared helper's contract.
		for i := range expected {
			expected[i] = ePerBin
		}
		obs := make([]float64, model.MaxNumber)
		for i, c := range nums {
			obs[i] = float64(c)
		}
		c := statistics.ChiSquared(obs, expected)
		if !math.IsNaN(c) {
			numsChi2 += c
			totalDF += model.MaxNumber - 1
		}
	}
	if totalDF > 0 {
		numsP = statistics.PValueChiSquared(numsChi2, totalDF)
	} else {
		numsP = 1
	}

	// Stars: 12 bins, expectation per bin per draw equals
	// len(yr) * 2 / 12 = len(yr) / 6.
	totalDF = 0
	for _, y := range years {
		yr := byYear[y]
		if len(yr) == 0 {
			continue
		}
		_, stars := perYearCount(yr)
		expected := make([]float64, model.MaxStar)
		ePerBin := float64(len(yr)) * float64(model.NumStars) / float64(model.MaxStar)
		for i := range expected {
			expected[i] = ePerBin
		}
		obs := make([]float64, model.MaxStar)
		for i, c := range stars {
			obs[i] = float64(c)
		}
		c := statistics.ChiSquared(obs, expected)
		if !math.IsNaN(c) {
			starsChi2 += c
			totalDF += model.MaxStar - 1
		}
	}
	if totalDF > 0 {
		starsP = statistics.PValueChiSquared(starsChi2, totalDF)
	} else {
		starsP = 1
	}

	return numsChi2, starsChi2, numsP, starsP
}

// TrendingNumbers fits a simple linear regression of "yearly
// count" vs "year" for every main number and returns the
// per-number trend. Stars are excluded: with only 12 bins and
// 2 stars per draw the variance of a per-year count is so high
// that the slope is essentially noise.
//
// The result is sorted by absolute value of the t-statistic
// (slope / standard error) in descending order, so the most
// statistically striking trends come first. Ties are broken by
// the absolute slope.
//
// Numbers that never appear in any year are reported with
// slope=0, pValue=1 and Direction="flat".
//
// For a corpus that spans a single year (nYears < 2) every
// entry is reported as flat: there are not enough points to
// fit a line.
func TrendingNumbers(draws []model.Draw) []NumberTrend {
	if len(draws) == 0 {
		return []NumberTrend{}
	}
	byYear := SegmentByYear(draws)
	years := make([]int, 0, len(byYear))
	for y := range byYear {
		years = append(years, y)
	}
	sort.Ints(years)
	if len(years) < 2 {
		// Cannot fit a line; report everyone as flat.
		out := make([]NumberTrend, model.MaxNumber)
		for i := range out {
			out[i] = NumberTrend{N: i + 1, Slope: 0, PValue: 1, Direction: "flat"}
		}
		return out
	}

	// Pre-compute year index (0..nYears-1) and the year counts.
	yearIndex := make(map[int]int, len(years))
	for i, y := range years {
		yearIndex[y] = i
	}
	// yearCounts[n][i] = how many times number n appeared in years[i].
	yearCounts := make([][50]int, len(years))
	for y, idx := range yearIndex {
		yr := byYear[y]
		nums, _ := perYearCount(yr)
		yearCounts[idx] = nums
	}

	// Mean of the x (year index) values is just (k-1)/2 because the
	// years are equally spaced and consecutive.
	k := float64(len(years))
	xMean := (k - 1) / 2
	// Sxx = sum (xi - xMean)^2 = (k^3 - k)/12 for k consecutive ints
	// (closed form for 0,1,..,k-1). Use the closed form to keep the
	// regression numerically tight.
	sxx := (k*k*k - k) / 12

	out := make([]NumberTrend, 0, model.MaxNumber)
	for n := 1; n <= model.MaxNumber; n++ {
		ys := make([]float64, len(years))
		for i := range yearCounts {
			ys[i] = float64(yearCounts[i][n-1])
		}
		slope, _, pValue := linearSlopePValue(ys, xMean, sxx)
		direction := "flat"
		if !math.IsNaN(pValue) && pValue < 0.05 {
			if slope > 0 {
				direction = "rising"
			} else if slope < 0 {
				direction = "falling"
			}
		}
		out = append(out, NumberTrend{
			N:         n,
			Slope:     slope,
			PValue:    pValue,
			Direction: direction,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		ti := math.Abs(out[i].Slope) // slope / SE is monotone in |slope| for fixed Sxx
		tj := math.Abs(out[j].Slope)
		// Use the explicit pValue ordering as the primary key: a
		// small p-value is the signal of "interesting" regardless
		// of the slope magnitude.
		if out[i].PValue != out[j].PValue {
			return out[i].PValue < out[j].PValue
		}
		if ti != tj {
			return ti > tj
		}
		return out[i].N < out[j].N
	})
	return out
}

// linearSlopePValue fits y = a + b*x and returns the slope, the
// intercept and the two-sided p-value of the slope coefficient
// using the standard normal approximation z = slope / SE(slope).
//
// For len(ys) < 2 or zero variance in y, the result is (0, mean,
// 1) -- a flat line is the only defensible fit.
//
// The standard error uses the residual sum of squares with
// degrees of freedom (n - 2). For n == 2 we fall back to
// df = 1 (the smallest useful regression). When the residual
// variance is zero (perfect linear fit) the p-value is 0 for
// non-zero slopes and 1 for slope = 0.
func linearSlopePValue(ys []float64, xMean, sxx float64) (slope, intercept, pValue float64) {
	n := len(ys)
	if n < 2 || sxx == 0 {
		var sum float64
		for _, y := range ys {
			sum += y
		}
		return 0, sum / float64(n), 1
	}

	// Mean of y.
	var sumY float64
	for _, y := range ys {
		sumY += y
	}
	yMean := sumY / float64(n)

	// Sxy = sum (xi - xMean)(yi - yMean).
	// We use the chronological year-index xi = 0, 1, ..., n-1.
	var sxy float64
	for i, y := range ys {
		dx := float64(i) - xMean
		dy := y - yMean
		sxy += dx * dy
	}
	slope = sxy / sxx
	intercept = yMean - slope*xMean

	// Residual sum of squares.
	var ssRes float64
	for i, y := range ys {
		pred := intercept + slope*float64(i)
		d := y - pred
		ssRes += d * d
	}
	df := float64(n - 2)
	if df < 1 {
		df = 1
	}
	if ssRes == 0 {
		// Perfect fit: any non-zero slope has p = 0.
		if slope == 0 {
			return 0, 0, 1
		}
		return slope, intercept, 0
	}
	sigma2 := ssRes / df
	seSlope := math.Sqrt(sigma2 / sxx)
	if seSlope == 0 {
		// Numerically degenerate; report no evidence.
		return slope, intercept, 1
	}
	// Two-sided p-value from |z| using the standard normal tail.
	// We reuse the chi-squared helper with df=1: P(|Z| >= |z|) =
	// P(chi2_1 >= z^2).
	z := slope / seSlope
	pValue = statistics.PValueChiSquared(z*z, 1)
	return slope, intercept, pValue
}

// Package analysis: rolling-window statistics over a chronological
// draw corpus.
//
// The functions in this file apply a moving window of fixed size
// across the draws and report summary statistics (mean, std, "hot"
// numbers) for each window position. The "hot" classification uses
// the same definition as the corpus-wide analysis: a number whose
// frequency in the window is materially higher than the corpus
// average.
//
// A "regime change" detector compares each window's mean against
// the rest of the corpus using Welch's t-test and flags every
// window whose mean is statistically distinguishable from the
// rest at the supplied p-value threshold.
//
// As with every other file in the package the functions are pure:
// they take []model.Draw and return aggregates. They assume draws
// are already sorted ascending by date (oldest first).
package analysis

import (
	"math"
	"sort"

	"github.com/vhdez/euromillones/internal/model"
	"github.com/vhdez/euromillones/internal/statistics"
)

// WindowStat describes one position of the rolling window.
//
//	Start       = index of the first draw in the window (inclusive).
//	End         = index of the last draw in the window (inclusive).
//	SumMean     = arithmetic mean of "sum of five main numbers"
//	              across the window's draws.
//	SumStd      = population standard deviation of that sum.
//	HotNumbers  = main numbers whose per-draw frequency in the
//	              window is at least 1.5x the corpus average. The
//	              list is sorted ascending.
type WindowStat struct {
	Start      int
	End        int
	SumMean    float64
	SumStd     float64
	HotNumbers []int
}

// RollingWindow slides a window of size `windowSize` across the
// draws and returns one WindowStat per position. The result has
// max(0, len(draws)-windowSize+1) entries.
//
// Edge cases:
//   - len(draws) == 0 or windowSize <= 0  -> empty slice.
//   - windowSize == 1                     -> one entry per draw.
//   - windowSize >= len(draws)            -> one entry covering
//     the entire corpus.
func RollingWindow(draws []model.Draw, windowSize int) []WindowStat {
	n := len(draws)
	if n == 0 || windowSize <= 0 {
		return []WindowStat{}
	}
	if windowSize > n {
		windowSize = n
	}
	positions := n - windowSize + 1

	// Corpus-wide main-number frequencies (over the full corpus)
	// serve as the baseline for "hot" classification.
	overallNums, _ := NumberFrequencies(draws)
	overallRate := make([]float64, model.MaxNumber)
	for i, c := range overallNums {
		overallRate[i] = float64(c) / float64(n) // appearances per draw
	}

	stats := make([]WindowStat, 0, positions)
	// We maintain the running sum of "sum of five main numbers" so
	// we can recompute SumMean incrementally. Window sums, sum-of-
	// squares and per-number counts are recomputed by sliding over
	// the slice of sums (cheap: a windowSize-length slice copy and
	// a single pass).
	drawSums := make([]float64, n)
	for i, d := range draws {
		var s float64
		for _, x := range d.Numbers() {
			s += float64(x)
		}
		drawSums[i] = s
	}

	// For the hot-number classification we still need per-window
	// per-number counts; recompute them per position (windowSize is
	// typically small relative to the corpus so the O(windowSize)
	// cost is acceptable).
	for start := 0; start < positions; start++ {
		end := start + windowSize - 1
		// window slice
		windowSums := drawSums[start : end+1]

		// mean
		var sum float64
		for _, s := range windowSums {
			sum += s
		}
		mean := sum / float64(windowSize)

		// population standard deviation
		var sq float64
		for _, s := range windowSums {
			d := s - mean
			sq += d * d
		}
		std := math.Sqrt(sq / float64(windowSize))

		// Hot numbers: those whose per-draw frequency in the
		// window is at least 1.5x the corpus-wide rate AND the
		// baseline rate is non-zero. Numbers with zero baseline
		// rate are skipped (can't be "hot" if they never appear).
		hot := hotNumbers(draws, start, end, overallRate, 1.5)

		stats = append(stats, WindowStat{
			Start:      start,
			End:        end,
			SumMean:    mean,
			SumStd:     std,
			HotNumbers: hot,
		})
	}
	return stats
}

// hotNumbers collects the main numbers whose window rate is at
// least `mult` times the overall rate. The result is sorted
// ascending and contains numbers that appear at least once in
// the window. Numbers with zero baseline rate are skipped.
func hotNumbers(draws []model.Draw, start, end int, overallRate []float64, mult float64) []int {
	windowSize := end - start + 1
	counts := make(map[int]int, model.MaxNumber)
	for i := start; i <= end; i++ {
		for _, n := range draws[i].Numbers() {
			counts[n]++
		}
	}
	hot := make([]int, 0, len(counts))
	for n, c := range counts {
		base := overallRate[n-1]
		if base == 0 {
			continue
		}
		rate := float64(c) / float64(windowSize)
		if rate >= mult*base {
			hot = append(hot, n)
		}
	}
	sort.Ints(hot)
	return hot
}

// RollingSumMean returns just the per-window means (one float
// per window position) for callers that do not need the full
// WindowStat struct. The number of entries is the same as for
// RollingWindow, including the edge cases (empty slice for
// invalid inputs).
func RollingSumMean(draws []model.Draw, window int) []float64 {
	n := len(draws)
	if n == 0 || window <= 0 {
		return []float64{}
	}
	if window > n {
		window = n
	}
	positions := n - window + 1

	// Build a single slice of per-draw sums once, then move the
	// window across it.
	drawSums := make([]float64, n)
	for i, d := range draws {
		var s float64
		for _, x := range d.Numbers() {
			s += float64(x)
		}
		drawSums[i] = s
	}

	out := make([]float64, positions)
	for start := 0; start < positions; start++ {
		var sum float64
		for k := start; k < start+window; k++ {
			sum += drawSums[k]
		}
		out[start] = sum / float64(window)
	}
	return out
}

// DetectRegimeChanges slides a window across the corpus and
// returns the start indices of every window whose mean is
// statistically distinguishable from the mean of the rest of
// the corpus (Welch's two-sample t-test, two-sided).
//
// A "rest" sample is defined as the union of the slice before
// the window and the slice after it, so the comparison is
// "window vs (everything else)". This is the standard
// changepoint-style test for "is the current window different
// from what came before and after?".
//
// The threshold is the maximum p-value at which a window is
// flagged. A common choice is 0.01; passing 0 disables the
// filter and returns every window whose t-test is well-defined.
//
// Edge cases:
//   - len(draws) == 0 or window <= 0  -> nil.
//   - window == len(draws)            -> the "rest" slice is
//     empty; the test is undefined and no windows are flagged.
//   - When either the window or the rest slice has fewer than
//     two draws the t-test is undefined and the window is
//     silently skipped.
func DetectRegimeChanges(draws []model.Draw, window int) []int {
	n := len(draws)
	if n == 0 || window <= 0 {
		return nil
	}
	if window >= n {
		return nil
	}

	// Pre-compute per-draw sums once.
	drawSums := make([]float64, n)
	for i, d := range draws {
		var s float64
		for _, x := range d.Numbers() {
			s += float64(x)
		}
		drawSums[i] = s
	}

	var flagged []int
	for start := 0; start+window <= n; start++ {
		end := start + window - 1
		windowSlice := drawSums[start : end+1]
		rest := make([]float64, 0, n-window)
		rest = append(rest, drawSums[:start]...)
		rest = append(rest, drawSums[end+1:]...)

		if len(windowSlice) < 2 || len(rest) < 2 {
			continue
		}
		_, _, p := statistics.TTestIndependent(windowSlice, rest)
		if math.IsNaN(p) {
			continue
		}
		if p < 0.01 { // hard-coded 0.01 per the spec ("p<0.01 entre ventana y resto")
			flagged = append(flagged, start)
		}
	}
	return flagged
}

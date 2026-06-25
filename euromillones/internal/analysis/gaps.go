// Package analysis: gap analysis on the Euromillones draw corpus.
//
// This file holds the F7a "descriptive gaps" block. A "gap" here
// is the distance between two *consecutive* main numbers inside a
// single sorted draw. For a draw with numbers [a < b < c < d < e]
// the gaps are [b-a, c-b, d-c, e-d] -- exactly 4 gaps per draw.
//
// The primitives in this file are pure: they consume
// []model.Draw and return aggregates, with no I/O and no global
// state, so they are trivially testable with hand-crafted
// fixtures.
//
// Companion files in the same package add:
//   - inferential statistics (gaps_stats.go)
//   - train/test pattern drift (gaps_backtest.go)
//   - generation rules (gaps_rules.go)
package analysis

import (
	"math"
	"sort"

	"github.com/vhdez/euromillones/internal/model"
)

// GapsPerDraw is the canonical number of gaps produced by a
// sorted 5-number draw: 4 (the 4 inter-point distances).
const GapsPerDraw = model.NumNumbers - 1

// Bin describes one bin of the gap histogram.
//
//	Lo, Hi  = inclusive lower / upper edges of the bin (Hi < Lo
//	          means "no upper bound"; the last bin in the
//	          histogram is always open-ended)
//	Count   = number of gap values that fall inside the bin
type Bin struct {
	Lo    int
	Hi    int
	Count int
}

// Stats is the seven-number summary returned by GapStatistics
// for any float-valued sample.
type Stats struct {
	Mean   float64
	Std    float64
	Median float64
	Min    float64
	Max    float64
	Q25    float64
	Q75    float64
}

// ComputeGaps returns the 4 consecutive gaps inside the sorted
// five numbers of a single draw.
//
// Example: [7, 13, 39, 47, 50] -> [6, 26, 8, 3].
//
// The five numbers are sorted defensively (Draw numbers are
// stored sorted by convention but the function tolerates an
// out-of-order fixture) so the gaps are always positive.
//
// Returns an empty slice when the draw contains fewer than two
// distinct numbers (which should never happen for a valid
// Euromillones draw, but the function is defensive against
// malformed input).
func ComputeGaps(d model.Draw) []int {
	nums := append([]int(nil), d.Numbers()...)
	sort.Ints(nums)
	if len(nums) < 2 {
		return []int{}
	}
	gaps := make([]int, 0, len(nums)-1)
	for i := 1; i < len(nums); i++ {
		gaps = append(gaps, nums[i]-nums[i-1])
	}
	return gaps
}

// AllGaps flattens the per-draw gap arrays into a single slice
// of length 4 * len(draws).
//
// For an empty corpus the result is a non-nil but empty slice.
func AllGaps(draws []model.Draw) []int {
	out := make([]int, 0, GapsPerDraw*len(draws))
	for _, d := range draws {
		out = append(out, ComputeGaps(d)...)
	}
	return out
}

// GapHistogram bins the gap values of the corpus into
// half-open [Lo, Hi] bins of width binSize. The number of
// bins is fixed at universe/binSize (universe = MaxNumber = 50)
// so the result is comparable across datasets; the last bin
// is open-ended (Hi = -1) and collects every gap >= the
// previous boundary (including the largest observed gaps).
//
// Example for binSize=5: bins are [0,4], [5,9], [10,14], ...
// [40,44], [45,+∞). A gap of 49 lands in the last bin.
//
// Edge cases:
//   - len(draws) == 0      -> one bin per universe/binSize with
//                             Count = 0
//   - binSize <= 0         -> a single open bin with the total count
//   - binSize > MaxNumber  -> a single bin with the total count
//
// Negative gap values are not produced by valid draws but the
// function tolerates them (they land in the first bin).
func GapHistogram(draws []model.Draw, binSize int) []Bin {
	if binSize <= 0 || binSize > model.MaxNumber {
		// Degenerate input: lump everything in one open-ended bin.
		open := Bin{Lo: 0, Hi: -1, Count: 0}
		for _, d := range draws {
			open.Count += len(ComputeGaps(d))
		}
		return []Bin{open}
	}
	nBins := model.MaxNumber / binSize
	if nBins < 1 {
		nBins = 1
	}
	bins := make([]Bin, nBins)
	for i := range bins {
		bins[i].Lo = i * binSize
		bins[i].Hi = (i+1)*binSize - 1
	}
	for _, d := range draws {
		for _, g := range ComputeGaps(d) {
			idx := g / binSize
			if idx < 0 {
				idx = 0
			}
			if idx >= nBins {
				idx = nBins - 1
			}
			bins[idx].Count++
		}
	}
	// Mark the last bin as open-ended so the caller knows the
	// "max" edge is not a hard cap.
	bins[len(bins)-1].Hi = -1
	return bins
}

// GapStatistics returns the seven-number summary of the gap
// distribution (mean, std, median, min, max, q25, q75).
//
// For an empty corpus every field is 0.
func GapStatistics(draws []model.Draw) Stats {
	all := AllGaps(draws)
	if len(all) == 0 {
		return Stats{}
	}
	sample := make([]float64, len(all))
	var sum float64
	for i, g := range all {
		sample[i] = float64(g)
		sum += float64(g)
	}
	mean := sum / float64(len(sample))
	var ss float64
	for _, v := range sample {
		d := v - mean
		ss += d * d
	}
	std := math.Sqrt(ss / float64(len(sample)))
	cp := append([]float64(nil), sample...)
	sort.Float64s(cp)
	q := func(p float64) float64 { return quantileSorted(cp, p) }
	return Stats{
		Mean:   mean,
		Std:    std,
		Median: q(0.5),
		Min:    cp[0],
		Max:    cp[len(cp)-1],
		Q25:    q(0.25),
		Q75:    q(0.75),
	}
}

// quantileSorted returns the p-quantile (0 <= p <= 1) of an
// already-sorted slice using linear interpolation between the
// two nearest order statistics (the "type 7" / SAS-5 / numpy
// default convention).
func quantileSorted(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[n-1]
	}
	pos := p * float64(n-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// DrawRange returns max(nums) - min(nums) for each draw in
// the corpus.
//
// For an empty corpus the result is a non-nil but empty slice.
func DrawRange(draws []model.Draw) []int {
	out := make([]int, 0, len(draws))
	for _, d := range draws {
		nums := d.Numbers()
		if len(nums) == 0 {
			continue
		}
		out = append(out, nums[len(nums)-1]-nums[0])
	}
	return out
}

// MinGapPerDraw returns the smallest gap of each draw.
// The result has one entry per draw (in the same order).
// Draws with fewer than two numbers contribute 0.
func MinGapPerDraw(draws []model.Draw) []int {
	out := make([]int, 0, len(draws))
	for _, d := range draws {
		g := ComputeGaps(d)
		if len(g) == 0 {
			out = append(out, 0)
			continue
		}
		m := g[0]
		for _, v := range g[1:] {
			if v < m {
				m = v
			}
		}
		out = append(out, m)
	}
	return out
}

// MaxGapPerDraw returns the largest gap of each draw.
// The result has one entry per draw (in the same order).
// Draws with fewer than two numbers contribute 0.
func MaxGapPerDraw(draws []model.Draw) []int {
	out := make([]int, 0, len(draws))
	for _, d := range draws {
		g := ComputeGaps(d)
		if len(g) == 0 {
			out = append(out, 0)
			continue
		}
		m := g[0]
		for _, v := range g[1:] {
			if v > m {
				m = v
			}
		}
		out = append(out, m)
	}
	return out
}

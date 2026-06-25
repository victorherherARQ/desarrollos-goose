// Package analysis: Shannon entropy and mutual information
// diagnostics on the Euromillones draw corpus.
//
// This file holds the F7b "entropy / mutual information" block.
// The five exported primitives are:
//
//   - EntropyNumber / EntropyStars: marginal Shannon entropy of
//     the "which main number / star is drawn" question, in bits.
//   - MutualInfoNumbers: the 50x50 mutual-information matrix
//     between every pair of main numbers, returned as a flat
//     slice of length 2500 indexed [i*50 + j] with i, j in
//     0..49 (representing values 1..50).
//   - MutualInfoSumAutocorr: the lagged mutual information
//     between the per-draw sum at time t and the per-draw sum
//     at time t+lag, for lag = 1..maxLag.
//   - CoverageDraws: how many of the C(50, 5) = 2,118,760
//     possible 5-number combinations have been observed in the
//     corpus, and the total number of slots.
//
// As in every other file in this package the functions are pure:
// they only consume []model.Draw and return aggregates, with no
// I/O and no global state.
package analysis

import (
	"math"

	"github.com/vhdez/euromillones/internal/model"
)

// NumCombinations is the size of the 5-of-50 combination space
// (C(50, 5) = 2,118,760). It is exported so command-line tools
// can show the same denominator in their Markdown reports.
const NumCombinations = 2118760

// EntropyNumber returns the Shannon entropy (in bits) of the
// marginal distribution "which main number is drawn", treating
// each appearance of a number in a draw as an independent sample.
//
// The maximum entropy (uniform over 50 numbers) is log2(50)
// ≈ 5.6438 bits; the empirical entropy should be very close to
// that if the draw is fair.
//
// For an empty corpus the function returns 0.
func EntropyNumber(draws []model.Draw) float64 {
	if len(draws) == 0 {
		return 0
	}
	nums, _ := NumberFrequencies(draws)
	countSlice := make([]int, model.MaxNumber)
	for i := range nums {
		countSlice[i] = nums[i]
	}
	return EntropyShannon(countSlice)
}

// EntropyStars returns the Shannon entropy (in bits) of the
// marginal distribution "which star is drawn", with the maximum
// uniform entropy being log2(12) ≈ 3.5850 bits.
//
// For an empty corpus the function returns 0.
func EntropyStars(draws []model.Draw) float64 {
	if len(draws) == 0 {
		return 0
	}
	_, stars := NumberFrequencies(draws)
	countSlice := make([]int, model.MaxStar)
	for i := range stars {
		countSlice[i] = stars[i]
	}
	return EntropyShannon(countSlice)
}

// MutualInfoNumbers computes the symmetric mutual information
// matrix between every pair of main numbers and returns it as
// a flat slice of length model.MaxNumber * model.MaxNumber =
// 2500 indexed [i*MaxNumber + j] for i, j in 0..49 (so the entry
// for the pair (i, j) -- representing main numbers i+1, j+1 --
// sits at index i*50+j).
//
// The matrix is symmetric: entry[i*50+j] == entry[j*50+i].
// Diagonal entries are zero by construction (MI(X, X) = H(X)
// is *not* returned; the function follows the standard
// convention of returning "off-diagonal" mutual information).
//
// Methodology:
//
//  1. For each pair (i, j) count the four co-occurrence buckets
//     (both present, only i, only j, neither) using the whole
//     corpus.
//  2. Treat the buckets as a 2x2 contingency table and derive
//     mutual information from it:
//     MI = Σ p(x, y) log2( p(x, y) / (p(x) p(y)) )
//
// Zero entries (and zero expected entries) yield an MI of 0;
// the returned matrix is therefore finite everywhere.
//
// For an empty corpus the result is an all-zero slice of length
// 2500.
func MutualInfoNumbers(draws []model.Draw) []float64 {
	out := make([]float64, model.MaxNumber*model.MaxNumber)
	n := len(draws)
	if n == 0 {
		return out
	}

	// Pre-compute the per-draw indicator for each main number so
	// the inner pair loop is O(1) per (i, j).
	has := make([][model.MaxNumber]bool, n)
	for i, d := range draws {
		for _, x := range d.Numbers() {
			if x >= model.MinNumber && x <= model.MaxNumber {
				has[i][x-1] = true
			}
		}
	}

	// Marginals: count how many draws contain each number.
	marginal := make([]int, model.MaxNumber)
	for i := 0; i < n; i++ {
		for j := 0; j < model.MaxNumber; j++ {
			if has[i][j] {
				marginal[j]++
			}
		}
	}

	for i := 0; i < model.MaxNumber; i++ {
		// MI(i, i) = 0 by convention (no diagonal).
		out[i*model.MaxNumber+i] = 0
		for j := i + 1; j < model.MaxNumber; j++ {
			// 2x2 contingency table: rows = {i, not i}, cols = {j, not j}.
			var n11, n10, n01 int
			for k := 0; k < n; k++ {
				ai, aj := has[k][i], has[k][j]
				switch {
				case ai && aj:
					n11++
				case ai && !aj:
					n10++
				case !ai && aj:
					n01++
				}
			}
			n00 := n - n11 - n10 - n01
			nf := float64(n)
			// Mutual information in bits.
			mi := mi2x2(float64(n11)/nf, float64(n10)/nf, float64(n01)/nf, float64(n00)/nf)
			out[i*model.MaxNumber+j] = mi
			out[j*model.MaxNumber+i] = mi
		}
	}
	return out
}

// mi2x2 returns the mutual information in bits of a 2x2 table
// described by the four cell probabilities p11, p10, p01, p00.
// Cells with p = 0 contribute 0 (since 0 log 0 = 0).
func mi2x2(p11, p10, p01, p00 float64) float64 {
	p1 := p11 + p10 // P(row 1)
	p0 := p01 + p00 // P(row 0)
	q1 := p11 + p01 // P(col 1)
	q0 := p10 + p00 // P(col 0)
	mi := 0.0
	add := func(p, pa, pb float64) {
		if p > 0 && pa > 0 && pb > 0 {
			mi += p * math.Log2(p/(pa*pb))
		}
	}
	add(p11, p1, q1)
	add(p10, p1, q0)
	add(p01, p0, q1)
	add(p00, p0, q0)
	return mi
}

// MutualInfoSumAutocorr returns the mutual information (in bits)
// between the per-draw sum of the five main numbers at time t
// and the same sum at time t+lag, for every lag in 1..maxLag.
//
// Methodology:
//
//  1. Discretise each sum into a finite alphabet by binning it
//     into ceil(log2(nDraws) + 1) equiprobable bins (a Freedman-
//     Diaconis-style coarse-binning that avoids the need to
//     choose the bin width by hand).
//  2. Form the (X_t, X_{t+lag}) pair histogram and compute the
//     mutual information in bits.
//
// The result has length maxLag (indices 0..maxLag-1, where the
// entry at index lag-1 corresponds to that lag). For
// len(draws) <= maxLag the result is an all-zero slice of
// length maxLag.
func MutualInfoSumAutocorr(draws []model.Draw, maxLag int) []float64 {
	out := make([]float64, maxLag)
	n := len(draws)
	if n <= maxLag || maxLag <= 0 {
		return out
	}

	// Per-draw sums.
	sums := make([]float64, n)
	for i, d := range draws {
		var s float64
		for _, x := range d.Numbers() {
			s += float64(x)
		}
		sums[i] = s
	}

	// Coarse equiprobable binning. Sturge's rule gives
	// nbins = ceil(log2(n) + 1).
	nbins := int(math.Ceil(math.Log2(float64(n))+1)) + 1
	if nbins < 2 {
		nbins = 2
	}
	if nbins > n {
		nbins = n
	}
	// Build cut points at the (k * (n-1) / nbins)-th order statistic
	// of sums. We sort a copy to find the cuts without mutating the
	// input.
	cp := append([]float64(nil), sums...)
	sortFloat64s(cp)
	// Bin boundaries: strictly increasing from cp[0] to cp[n-1].
	// Bins are [bound[k], bound[k+1]), so we add nbins-1 internal
	// cut points.
	cut := make([]float64, nbins+1)
	cut[0] = cp[0]
	cut[nbins] = cp[n-1]
	for k := 1; k < nbins; k++ {
		idx := k * (n - 1) / nbins
		cut[k] = cp[idx]
	}
	// Digitise each sum.
	bin := make([]int, n)
	for i, s := range sums {
		b := 0
		// Walk from the high end down so we don't have to special-
		// case the right boundary.
		for k := nbins; k > 0; k-- {
			if s >= cut[k] {
				b = k
				break
			}
		}
		if b >= nbins {
			b = nbins - 1
		}
		bin[i] = b
	}

	// For each lag, accumulate the (X_t, X_{t+lag}) joint histogram
	// and the marginals, then derive MI in bits.
	for lag := 1; lag <= maxLag; lag++ {
		pairs := n - lag
		if pairs <= 0 {
			out[lag-1] = 0
			continue
		}
		// joint[k][l] = number of pairs in (k, l).
		joint := make([][]int, nbins)
		for k := range joint {
			joint[k] = make([]int, nbins)
		}
		rowSum := make([]int, nbins)
		colSum := make([]int, nbins)
		for t := 0; t+lag < n; t++ {
			a, b := bin[t], bin[t+lag]
			joint[a][b]++
			rowSum[a]++
			colSum[b]++
		}
		pf := float64(pairs)
		mi := 0.0
		for k := 0; k < nbins; k++ {
			for l := 0; l < nbins; l++ {
				p := float64(joint[k][l]) / pf
				pr := float64(rowSum[k]) / pf
				pc := float64(colSum[l]) / pf
				if p > 0 && pr > 0 && pc > 0 {
					mi += p * math.Log2(p / (pr * pc))
				}
			}
		}
		out[lag-1] = mi
	}
	return out
}

// CoverageDraws returns the number of distinct 5-number
// combinations that appear in the corpus and the total number of
// such combinations (C(50, 5) = 2,118,760). The "covered" count
// counts each unique combination once regardless of how many
// times it was drawn.
//
// For an empty corpus covered = 0.
func CoverageDraws(draws []model.Draw) (covered, total int) {
	total = NumCombinations
	if len(draws) == 0 {
		return 0, total
	}
	seen := make(map[uint64]struct{}, len(draws))
	for _, d := range draws {
		key := combinationKey(d.Numbers())
		seen[key] = struct{}{}
	}
	return len(seen), total
}

// combinationKey packs a sorted 5-number slice into a single
// uint64 so the combination can be used as a map key without
// the overhead of a [5]int array. Each number takes 6 bits
// (values 1..50 fit in 6 bits with the high bit unused), so the
// key uses 5*6 = 30 bits and never overflows.
func combinationKey(nums []int) uint64 {
	// Defensive copy + sort so the caller does not need to keep
	// the slice sorted for the key to be stable.
	cp := append([]int(nil), nums...)
	// Inline insertion sort (5 elements, no need for sort package).
	for i := 1; i < len(cp); i++ {
		v := cp[i]
		j := i - 1
		for j >= 0 && cp[j] > v {
			cp[j+1] = cp[j]
			j--
		}
		cp[j+1] = v
	}
	var key uint64
	for i, n := range cp {
		key |= uint64(uint64(n)&0x3F) << uint(6*i)
	}
	return key
}

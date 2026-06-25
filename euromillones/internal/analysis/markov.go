// Package analysis: first-order Markov analysis on a chronological
// draw corpus.
//
// The functions in this file answer two related questions:
//
//   1. How often is main number i in draw t followed by main
//      number j in draw t+1? (TransitionMatrix)
//   2. For each main number n, is the sequence of "n appears /
//      does not appear" indistinguishable from a random coin
//      flip? (RunTest)
//
// Transitions whose observed count is statistically distinguishable
// from the marginal expectation (chi-squared above a threshold)
// are surfaced as NumberTransition records.
//
// Like every other file in the package, the functions are pure:
// they only consume []model.Draw and return aggregate values.
// They assume draws are already sorted ascending by date.
//
// Scope: this file restricts the Markov analysis to the main
// numbers (1..50). Stars are excluded because there are only
// two stars per draw; transition counts would be far too small
// to support any statistical claim.
package analysis

import (
	"math"
	"sort"

	"github.com/vhdez/euromillones/internal/model"
)

// NumberTransition describes a single (i -> j) transition that
// is statistically interesting.
//
//	From      = the "preceding" main number (1..50)
//	To        = the "following" main number (1..50)
//	Count     = observed number of times a draw containing From
//	            was immediately followed by a draw containing To
//	Expected  = expected count under independence (= draws with
//	            From * P(To in any draw) = draws_with_from *
//	            draws_with_to / total_draws)
//	Chi2      = Pearson chi-squared contribution of the (From, To)
//	            cell against the independence null
type NumberTransition struct {
	From     int
	To       int
	Count    int
	Expected float64
	Chi2     float64
}

// TransitionMatrix counts the number of times a main number i
// in draw t is followed by a main number j in draw t+1.
//
// The matrix is indexed [i-1][j-1] for values in 1..50, so
// counts[i-1][j-1] is the number of t such that i in draws[t]
// and j in draws[t+1]. Note that this is an asymmetric count:
// i followed by j and j followed by i are different entries.
//
// With n draws there are n-1 transitions, so the matrix sums to
// at most 5*(n-1) (each draw contributes 5 numbers, each of
// which pairs with 5 numbers in the next draw). The matrix can
// be smaller than 5*(n-1) when a draw contains the same number
// in both halves of a transition (which only happens if a number
// appears in two consecutive draws -- it does, that's the whole
// point).
//
// For n < 2 the matrix is zero everywhere.
func TransitionMatrix(draws []model.Draw) [50][50]int {
	var mat [50][50]int
	if len(draws) < 2 {
		return mat
	}
	for t := 0; t < len(draws)-1; t++ {
		a := map[int]struct{}{}
		for _, n := range draws[t].Numbers() {
			a[n] = struct{}{}
		}
		b := map[int]struct{}{}
		for _, n := range draws[t+1].Numbers() {
			b[n] = struct{}{}
		}
		for i := range a {
			for j := range b {
				mat[i-1][j-1]++
			}
		}
	}
	return mat
}

// RunTest computes the classic runs test (Wald-Wolfowitz) for a
// single main number. We treat each draw as a binary observation
// (the number appears or it doesn't) and test the null hypothesis
// "the sequence is random" by comparing the observed number of
// runs against its expected value under randomness.
//
// Definitions:
//
//	observedRuns = number of contiguous blocks of identical
//	               values (e.g. 1,1,0,0,1 -> 3 runs)
//	expectedRuns  = 1 + 2*n1*n0 / (n1 + n0)
//	               where n1 = count of 1s, n0 = count of 0s
//	sigma²        = 2*n1*n0*(2*n1*n0 - n1 - n0) /
//	               ((n1+n0)² * (n1+n0-1))
//	zScore        = (observed - expected) / sqrt(sigma²)
//
// The z-score is asymptotically standard-normal under H0. Large
// positive values mean more alternation than expected (the
// sequence is "zig-zagging"); large negative values mean more
// clustering than expected (long streaks of the same value).
//
// Edge cases:
//   - n = number of draws < 2  -> (0, 0, 0)
//   - n1 == 0 or n1 == n       -> no runs to speak of; the
//     number is constant across the corpus and the test is
//     degenerate. We return (1, 1, 0): one run, one expected
//     run, zero deviation.
//
// The function ignores `number` outside [1, 50] (it can still
// be called, but the counts are always zero).
func RunTest(draws []model.Draw, number int) (observedRuns, expectedRuns, zScore float64) {
	n := len(draws)
	if n < 2 {
		return 0, 0, 0
	}
	if number < 1 || number > model.MaxNumber {
		return 0, 0, 0
	}
	// Build the binary sequence.
	seq := make([]int, n)
	var n1 int
	for i, d := range draws {
		for _, x := range d.Numbers() {
			if x == number {
				seq[i] = 1
				n1++
				break
			}
		}
	}
	if n1 == 0 || n1 == n {
		// Constant sequence: exactly one run, one expected run,
		// zero deviation. This is a defensible degenerate limit.
		return 1, 1, 0
	}

	// Count runs.
	runs := 1
	for i := 1; i < n; i++ {
		if seq[i] != seq[i-1] {
			runs++
		}
	}
	observedRuns = float64(runs)
	n0 := float64(n - n1)
	n1f := float64(n1)
	denom := n1f + n0
	expectedRuns = 1 + 2*n1f*n0/(denom)
	// sigma² formula, per the Wald-Wolfowitz derivation:
	//   var(runs) = 2 n1 n0 (2 n1 n0 - n1 - n0) / [(n1+n0)² (n1+n0-1)]
	sigma2 := 2 * n1f * n0 * (2*n1f*n0 - n1f - n0) / (denom * denom * (denom - 1))
	if sigma2 <= 0 {
		// n=2 or otherwise degenerate: return observed/expected and
		// a z-score of 0 so callers do not divide by zero.
		return observedRuns, expectedRuns, 0
	}
	zScore = (observedRuns - expectedRuns) / math.Sqrt(sigma2)
	return observedRuns, expectedRuns, zScore
}

// FirstOrderMarkov extracts the transitions whose chi-squared
// contribution against the independence null exceeds the
// supplied threshold and returns them sorted by chi-squared
// descending (most striking first).
//
// Independence null: P(i then j) = P(i) * P(j), with marginals
// estimated from the corpus. The expected count for the (i, j)
// cell is
//
//	E[i][j] = draws_with_i * draws_with_j / n
//
// where draws_with_i is the number of draws containing i at
// any position, n is the total number of draws, and we only
// consider cells where E > 0 (cells with zero expected count
// are skipped to avoid divide-by-zero).
//
// To keep the result set focused we filter on a per-cell chi²
// (not a Bonferroni-adjusted omnibus test). The caller decides
// the threshold; a common choice is 10.83 (p < 0.001 with 1 df).
//
// For len(draws) < 2 the result is an empty slice.
func FirstOrderMarkov(draws []model.Draw, chi2Threshold float64) []NumberTransition {
	n := len(draws)
	if n < 2 {
		return []NumberTransition{}
	}

	// Marginal counts: how many draws contain each number.
	contain := make([]int, model.MaxNumber+1) // 1-indexed
	for _, d := range draws {
		seen := make(map[int]struct{}, model.NumNumbers)
		for _, x := range d.Numbers() {
			seen[x] = struct{}{}
		}
		for k := range seen {
			contain[k]++
		}
	}

	// Build a flattened list of (from, to) candidates with the
	// expected count > 0, then compute observed counts from the
	// transition matrix and the chi² contribution per cell.
	mat := TransitionMatrix(draws)
	nf := float64(n)
	out := make([]NumberTransition, 0)
	for i := 1; i <= model.MaxNumber; i++ {
		if contain[i] == 0 {
			continue
		}
		for j := 1; j <= model.MaxNumber; j++ {
			if contain[j] == 0 {
				continue
			}
			expected := float64(contain[i]) * float64(contain[j]) / nf
			if expected <= 0 {
				continue
			}
			obs := float64(mat[i-1][j-1])
			diff := obs - expected
			chi2 := diff * diff / expected
			if chi2 < chi2Threshold {
				continue
			}
			out = append(out, NumberTransition{
				From:     i,
				To:       j,
				Count:    mat[i-1][j-1],
				Expected: expected,
				Chi2:     chi2,
			})
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Chi2 != out[j].Chi2 {
			return out[i].Chi2 > out[j].Chi2
		}
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		return out[i].To < out[j].To
	})
	return out
}

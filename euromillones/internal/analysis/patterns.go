// Package analysis: pattern detection on a corpus of Euromillones draws.
//
// This file holds the F5 detectors: pair correlations, hot/cold numbers,
// gap analysis, and recency weights. Like descriptive.go the functions are
// pure: they consume a []model.Draw and return aggregated values, with no
// I/O so they stay trivially testable.
//
// Convention for time order: callers pass draws already sorted by date in
// ascending order (oldest first, most recent last). This is the natural
// shape produced by the repository layer and every algorithm below
// assumes that ordering.
package analysis

import (
	"math"
	"sort"

	"github.com/vhdez/euromillones/internal/model"
)

// PairStat describes the co-occurrence statistics between two
// main numbers across the whole draw history.
//
//	Support    = number of draws containing both N1 and N2.
//	Confidence = P(N2 | N1) = Support / count(N1).
//	Lift       = P(N1 ∧ N2) / (P(N1) * P(N2)).
//
// Lift == 1 means independence; > 1 means positive association;
// < 1 means negative association.
type PairStat struct {
	N1         int
	N2         int
	Support    int
	Confidence float64
	Lift       float64
}

// NumberStat describes a single main number's recent vs. baseline
// behaviour.
//
//	RecentCount   = times N appeared in the last `recentWindow` draws.
//	BaselineRate  = appearances per draw in the older slice.
//	Ratio         = recent rate / baseline rate (>1 hot, <1 cold).
type NumberStat struct {
	N            int
	RecentCount  int
	BaselineRate float64
	Ratio        float64
}

// GapStat describes the temporal gaps between appearances of a
// single main number.
//
//	LastSeen   = draw index of the last appearance (0-based); -1 if never.
//	CurrentGap = number of draws since LastSeen to the most recent draw.
//	MaxGap     = longest run of consecutive draws without the number.
type GapStat struct {
	N           int
	LastSeen    int
	CurrentGap  int
	MaxGap      int
}

// pairKey encodes an unordered pair of numbers into a single
// integer for use as a map key. Always stores the smaller number
// in the high bits so (a,b) and (b,a) collide on the same key.
func pairKey(a, b int) uint64 {
	lo, hi := a, b
	if lo > hi {
		lo, hi = hi, lo
	}
	return uint64(lo)<<32 | uint64(hi)
}

// PairCorrelations computes the lift between every pair of main
// numbers that co-occur in at least `minSupport` draws.
//
// The returned slice is sorted by lift in descending order, with
// ties broken by Support (higher first) and then by N1/N2 ascending
// for deterministic output.
//
// For a corpus smaller than 2 draws or with fewer than 2 distinct
// numbers seen, the result is an empty slice. If a pair has a
// zero marginal on either side the lift is defined as 0 (avoiding
// NaN), because zero marginals are statistical degeneracies, not
// meaningful associations.
func PairCorrelations(draws []model.Draw, minSupport int) []PairStat {
	n := len(draws)
	if n < 2 {
		return []PairStat{}
	}

	// Marginals: how many times each number appears in the corpus.
	counts := make(map[int]int, model.MaxNumber)
	// Pair support: how many draws contain both numbers of the pair.
	pairSupport := make(map[uint64]int, n*10)

	for _, d := range draws {
		nums := d.Numbers()
		for _, x := range nums {
			counts[x]++
		}
		// For each unordered pair (i,j) with i<j, bump its support.
		for i := 0; i < len(nums); i++ {
			for j := i + 1; j < len(nums); j++ {
				pairSupport[pairKey(nums[i], nums[j])]++
			}
		}
	}

	out := make([]PairStat, 0, len(pairSupport))
	nf := float64(n)
	for key, sup := range pairSupport {
		if sup < minSupport {
			continue
		}
		lo := int(key >> 32)
		hi := int(key & 0xFFFFFFFF)
		cLo := counts[lo]
		cHi := counts[hi]
		if cLo == 0 || cHi == 0 {
			// Degenerate: one of the numbers never appeared independently.
			// Skip rather than report a meaningless infinity/NaN.
			continue
		}
		confidence := float64(sup) / float64(cLo)
		lift := float64(sup) * nf / (float64(cLo) * float64(cHi))
		out = append(out, PairStat{
			N1:         lo,
			N2:         hi,
			Support:    sup,
			Confidence: confidence,
			Lift:       lift,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Lift != out[j].Lift {
			return out[i].Lift > out[j].Lift
		}
		if out[i].Support != out[j].Support {
			return out[i].Support > out[j].Support
		}
		if out[i].N1 != out[j].N1 {
			return out[i].N1 < out[j].N1
		}
		return out[i].N2 < out[j].N2
	})
	return out
}

// HotColdNumbers splits the corpus into a recent slice (the last
// `recentWindow` draws) and a baseline slice (everything older) and
// reports per-number counts in the recent slice plus the rate ratio.
//
// Definitions:
//   - RecentCount  = appearances of N in the last `recentWindow` draws.
//   - BaselineRate = appearances of N in the older slice / len(older slice).
//   - Ratio        = recent rate / baseline rate, where recent rate
//     = RecentCount / recentWindow.
//
// A number is "hot" if its Ratio is greater than 1 (over-represented
// recently) and "cold" if less than 1 (under-represented recently).
//
// Edge cases:
//   - If recentWindow <= 0, no recent slice exists and both slices are
//     empty; the function returns empty slices.
//   - If recentWindow >= len(draws), the baseline slice is empty; in
//     that case BaselineRate is 0 and Ratio defaults to math.Inf(1)
//     when RecentCount > 0, or 0 otherwise. Hot/cold classification is
//     still derivable from RecentCount alone in that regime.
//   - Numbers that never appear are excluded from both outputs.
//
// The function returns the numbers with hot ratios first (sorted by
// Ratio descending) and the cold ratios (sorted by Ratio ascending)
// afterwards.
func HotColdNumbers(draws []model.Draw, recentWindow int) (hot, cold []NumberStat) {
	n := len(draws)
	if recentWindow <= 0 || n == 0 {
		return []NumberStat{}, []NumberStat{}
	}
	if recentWindow > n {
		recentWindow = n
	}
	recentStart := n - recentWindow
	olderLen := recentStart // may be 0

	// Count appearances in each slice.
	recentCounts := make(map[int]int, model.MaxNumber)
	olderCounts := make(map[int]int, model.MaxNumber)
	for i, d := range draws {
		for _, x := range d.Numbers() {
			if i >= recentStart {
				recentCounts[x]++
			} else {
				olderCounts[x]++
			}
		}
	}

	// Union of numbers seen in either slice.
	seen := make(map[int]struct{}, model.MaxNumber)
	for k := range recentCounts {
		seen[k] = struct{}{}
	}
	for k := range olderCounts {
		seen[k] = struct{}{}
	}

	hot = make([]NumberStat, 0)
	cold = make([]NumberStat, 0)
	for num := range seen {
		rc := recentCounts[num]
		oc := olderCounts[num]
		var baselineRate float64
		if olderLen > 0 {
			baselineRate = float64(oc) / float64(olderLen)
		}
		recentRate := float64(rc) / float64(recentWindow)
		var ratio float64
		switch {
		case baselineRate == 0 && recentRate == 0:
			ratio = 0
		case baselineRate == 0:
			ratio = math.Inf(1)
		default:
			ratio = recentRate / baselineRate
		}
		ns := NumberStat{
			N:            num,
			RecentCount:  rc,
			BaselineRate: baselineRate,
			Ratio:        ratio,
		}
		if ratio > 1 {
			hot = append(hot, ns)
		} else if ratio < 1 {
			cold = append(cold, ns)
		}
		// ratio == 1 (perfectly stable) is intentionally dropped from
		// both lists to keep the output focused on the actionable
		// numbers; callers can reconstruct neutrals from the raw counts
		// if they need them.
	}

	sort.Slice(hot, func(i, j int) bool {
		return hot[i].Ratio > hot[j].Ratio
	})
	sort.Slice(cold, func(i, j int) bool {
		return cold[i].Ratio < cold[j].Ratio
	})
	return hot, cold
}

// GapAnalysis returns, for every main number that has ever appeared
// in the corpus, the index of its last appearance, the current gap
// to the most recent draw, and the maximum gap observed.
//
// "Maximum gap" includes the trailing gap (the run from the last
// appearance to the most recent draw) so that a number seen once
// at the start of the corpus reports the same value for MaxGap
// and CurrentGap.
//
// Numbers that never appear are omitted. For a corpus with zero
// draws the result is an empty slice.
//
// Output is sorted by N ascending for deterministic results.
func GapAnalysis(draws []model.Draw) []GapStat {
	if len(draws) == 0 {
		return []GapStat{}
	}

	lastSeen := make(map[int]int, model.MaxNumber)
	maxGap := make(map[int]int, model.MaxNumber)
	lastIndex := make(map[int]int, model.MaxNumber)

	lastIdx := len(draws) - 1
	for i, d := range draws {
		for _, n := range d.Numbers() {
			if prev, ok := lastIndex[n]; ok {
				gap := i - prev
				if gap > maxGap[n] {
					maxGap[n] = gap
				}
			}
			lastIndex[n] = i
			lastSeen[n] = i
		}
	}

	// Roll in the trailing gap (last appearance -> most recent draw).
	// For numbers seen only once this is the *only* gap observed, so
	// without this update their MaxGap would stay at zero and
	// misrepresent the actual drought at the tail of the corpus.
	for n, ls := range lastSeen {
		trailing := lastIdx - ls
		if trailing > maxGap[n] {
			maxGap[n] = trailing
		}
	}

	out := make([]GapStat, 0, len(lastSeen))
	for n, ls := range lastSeen {
		out = append(out, GapStat{
			N:          n,
			LastSeen:   ls,
			CurrentGap: lastIdx - ls,
			MaxGap:     maxGap[n],
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].N < out[j].N })
	return out
}

// RecencyWeights returns a slice of exponential-decay weights with
// one entry per draw, where the most recent draw has the largest
// weight and older draws decay according to the supplied halfLife.
//
// Formula (draw index i, 0 = oldest, n-1 = most recent):
//
//	w[i] = 2 ^ (-(n-1-i) / halfLife) / Z
//
// where Z is the normalizer that makes sum(w) == 1. With halfLife
// measured in "draws", a halfLife of, say, 50 means a draw 50
// positions back weighs half as much as the most recent draw.
//
// Edge cases:
//   - len(draws) == 0  -> nil slice.
//   - halfLife <= 0    -> the most recent draw gets all the weight
//     (1.0) and every older draw gets 0; the slice still sums to 1.
//   - halfLife is NaN  -> weights are all NaN; caller detects misuse.
func RecencyWeights(draws []model.Draw, halfLife float64) []float64 {
	n := len(draws)
	if n == 0 {
		return nil
	}
	if halfLife <= 0 || math.IsNaN(halfLife) {
		// Degenerate half-life: collapse everything onto the most
		// recent draw so the output still sums to 1.
		weights := make([]float64, n)
		if !math.IsNaN(halfLife) {
			weights[n-1] = 1.0
		} else {
			for i := range weights {
				weights[i] = math.NaN()
			}
		}
		return weights
	}
	weights := make([]float64, n)
	var sum float64
	for i := 0; i < n; i++ {
		age := float64(n - 1 - i)
		w := math.Exp2(-age / halfLife)
		weights[i] = w
		sum += w
	}
	if sum == 0 {
		// Numerically unlikely (would require halfLife ~ +Inf), but
		// handle defensively: assign all weight to the most recent
		// draw rather than divide by zero.
		weights[n-1] = 1
		return weights
	}
	for i := range weights {
		weights[i] /= sum
	}
	return weights
}
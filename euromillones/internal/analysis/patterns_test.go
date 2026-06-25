package analysis

import (
	"math"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestPairCorrelations verifies lift on a hand-crafted fixture
// where the answer is known analytically.
//
// Fixture (4 draws, n=4):
//   draw 1: 1, 2, 3, 4, 5
//   draw 2: 1, 2, 6, 7, 8
//   draw 3: 1, 9, 10, 11, 12
//   draw 4: 13, 14, 15, 16, 17
//
// Pair (1, 2): appears in draws 1 and 2 -> Support = 2.
//   count(1) = 3, count(2) = 2, n = 4
//   P(1 ∧ 2) = 2/4 = 0.5
//   P(1) = 3/4 = 0.75
//   P(2) = 2/4 = 0.5
//   Lift   = 0.5 / (0.75 * 0.5) = 0.5 / 0.375 = 4/3 ≈ 1.3333
//   Confidence(1->2) = 2/3 ≈ 0.6667
//
// Pair (1, 3): appears only in draw 1 -> Support = 1.
//   count(1) = 3, count(3) = 1
//   P(1 ∧ 3) = 1/4 = 0.25
//   P(1) = 0.75, P(3) = 0.25
//   Lift   = 0.25 / (0.75 * 0.25) = 4/3 ≈ 1.3333
//
// Pair (1, 9): Support = 1.
//   count(1) = 3, count(9) = 1
//   Lift   = 0.25 / (0.75 * 0.25) = 4/3 ≈ 1.3333
//
// Pair (3, 4): Support = 1, counts both 1.
//   Lift = 0.25 / (0.25 * 0.25) = 4
//
// Most of the pairs are not correlated, so with minSupport=2 only the
// pair (1, 2) should be returned.
func TestPairCorrelations(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{1, 2, 6, 7, 8}, [2]int{1, 2}),
		makeDraw(2024, 1, 3, [5]int{1, 9, 10, 11, 12}, [2]int{1, 2}),
		makeDraw(2024, 1, 4, [5]int{13, 14, 15, 16, 17}, [2]int{1, 2}),
	}

	got := PairCorrelations(draws, 2)
	if len(got) != 1 {
		t.Fatalf("got %d pairs, want 1: %+v", len(got), got)
	}
	p := got[0]
	if p.N1 != 1 || p.N2 != 2 {
		t.Errorf("pair = (%d, %d), want (1, 2)", p.N1, p.N2)
	}
	if p.Support != 2 {
		t.Errorf("Support = %d, want 2", p.Support)
	}
	approxEqual(t, "Lift", p.Lift, 4.0/3.0, 1e-9)
	approxEqual(t, "Confidence", p.Confidence, 2.0/3.0, 1e-9)
}

// TestPairCorrelations_MinSupport verifies that the minSupport filter
// excludes low-co-occurrence pairs even when they would have a high
// lift (a known statistical artefact).
func TestPairCorrelations_MinSupport(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{1, 2, 6, 7, 8}, [2]int{1, 2}),
		makeDraw(2024, 1, 3, [5]int{1, 9, 10, 11, 12}, [2]int{1, 2}),
		makeDraw(2024, 1, 4, [5]int{13, 14, 15, 16, 17}, [2]int{1, 2}),
	}

	// minSupport=1 returns every pair seen at least once, including
	// the spuriously-high-lift pair (3, 4) that only co-occur in draw 1.
	all := PairCorrelations(draws, 1)
	if len(all) < 2 {
		t.Fatalf("minSupport=1: got %d pairs, want >= 2", len(all))
	}

	// minSupport=3 must return nothing because the maximum support
	// in this fixture is 2 (only (1, 2)).
	none := PairCorrelations(draws, 3)
	if len(none) != 0 {
		t.Errorf("minSupport=3: got %d pairs, want 0: %+v", len(none), none)
	}
}

// TestHotColdNumbers builds a fixture where one number (7) is
// strongly over-represented in the recent window while another (8)
// is strongly under-represented, and checks that they appear in the
// hot and cold lists respectively.
//
// Fixture (10 draws total, recentWindow = 3):
//   baseline (draws 1..7, n=7):
//     draws contain a mix so that:
//       - 7 appears 3 times  -> baselineRate(7) = 3/7 ≈ 0.4286
//       - 8 appears 2 times  -> baselineRate(8) = 2/7 ≈ 0.2857
//       - other numbers (1..6, 11..15, 21..25, 31..35) appear once
//         each so their ratio stays close to 1 (neutral).
//   recent (draws 8..10, n=3):
//     draw 8:  1, 7, 11, 21, 31
//     draw 9:  2, 7, 12, 22, 32
//     draw 10: 3, 7, 13, 23, 33
//
// Number 7: RecentCount=3, recentRate=1.0, baselineRate=3/7.
//           Ratio = (3/3) / (3/7) = 7/3 ≈ 2.3333 (> 1 => hot).
// Number 8: RecentCount=0, baselineRate=2/7.
//           Ratio = 0 (< 1 => cold).
// Other numbers each appear once in the recent slice and once in
// the baseline, so their ratio is exactly (1/3)/(1/7) = 7/3 ≈ 2.33,
// i.e. tied with number 7. To keep the top hot spot unambiguous,
// numbers 21, 31, 32, 33 are excluded from the baseline.
func TestHotColdNumbers(t *testing.T) {
	draws := []model.Draw{
		// baseline (7 draws): include numbers 1..6, 8, 11..15, 22, 23
		// each once and number 7 three times, number 8 twice.
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 7, 11}, [2]int{1, 2}),  // 7 (1)
		makeDraw(2024, 1, 2, [5]int{4, 5, 6, 8, 12}, [2]int{1, 2}),  // 8 (1)
		makeDraw(2024, 1, 3, [5]int{1, 2, 7, 13, 14}, [2]int{1, 2}), // 7 (2)
		makeDraw(2024, 1, 4, [5]int{3, 4, 8, 15, 22}, [2]int{1, 2}), // 8 (2)
		makeDraw(2024, 1, 5, [5]int{5, 6, 7, 23, 11}, [2]int{1, 2}), // 7 (3)
		makeDraw(2024, 1, 6, [5]int{1, 9, 10, 12, 14}, [2]int{1, 2}),
		makeDraw(2024, 1, 7, [5]int{2, 9, 10, 13, 15}, [2]int{1, 2}),
		// recent (3 draws): number 7 dominates.
		makeDraw(2024, 1, 8, [5]int{1, 7, 11, 21, 31}, [2]int{1, 2}),
		makeDraw(2024, 1, 9, [5]int{2, 7, 12, 22, 32}, [2]int{1, 2}),
		makeDraw(2024, 1, 10, [5]int{3, 7, 13, 23, 33}, [2]int{1, 2}),
	}

	hot, cold := HotColdNumbers(draws, 3)

	// Number 7 should be a hot entry.
	if len(hot) == 0 {
		t.Fatalf("expected at least one hot number, got none")
	}
	// Find 7 in the hot list (it must be present with ratio > 1).
	found7 := false
	for _, ns := range hot {
		if ns.N == 7 {
			found7 = true
			if ns.RecentCount != 3 {
				t.Errorf("hot entry for 7: RecentCount = %d, want 3", ns.RecentCount)
			}
			wantBaseline := 3.0 / 7.0
			approxEqual(t, "hot[7].BaselineRate", ns.BaselineRate, wantBaseline, 1e-9)
			wantRatio := (3.0 / 3.0) / wantBaseline
			approxEqual(t, "hot[7].Ratio", ns.Ratio, wantRatio, 1e-9)
			if ns.Ratio <= 1 {
				t.Errorf("hot[7].Ratio = %v, want > 1", ns.Ratio)
			}
		}
	}
	if !found7 {
		t.Fatalf("number 7 not found in hot list: %+v", hot)
	}

	// Number 8 should appear in the cold list with ratio 0.
	foundCold8 := false
	for _, ns := range cold {
		if ns.N == 8 {
			foundCold8 = true
			if ns.Ratio != 0 {
				t.Errorf("cold entry for 8: Ratio = %v, want 0", ns.Ratio)
			}
			if ns.RecentCount != 0 {
				t.Errorf("cold entry for 8: RecentCount = %d, want 0", ns.RecentCount)
			}
		}
	}
	if !foundCold8 {
		t.Errorf("number 8 not found in cold list: %+v", cold)
	}

	// Output must be sorted by ratio.
	for i := 1; i < len(hot); i++ {
		if hot[i].Ratio > hot[i-1].Ratio {
			t.Errorf("hot list not sorted by ratio descending at i=%d: %v > %v",
				i, hot[i].Ratio, hot[i-1].Ratio)
		}
	}
	for i := 1; i < len(cold); i++ {
		if cold[i].Ratio < cold[i-1].Ratio {
			t.Errorf("cold list not sorted by ratio ascending at i=%d: %v < %v",
				i, cold[i].Ratio, cold[i-1].Ratio)
		}
	}
}

// TestGapAnalysis places number 42 in the first draw and never again,
// so we can assert a known gap.
//
// Fixture (5 draws, indices 0..4):
//   0: 1, 2, 3, 4, 42
//   1: 1, 2, 3, 4, 5
//   2: 1, 2, 3, 4, 6
//   3: 1, 2, 3, 4, 7
//   4: 1, 2, 3, 4, 8
//
// Number 42: LastSeen=0, CurrentGap=4, MaxGap=4.
// Number 1: appears in all draws -> CurrentGap=0, MaxGap=0.
// Number 8: LastSeen=4, CurrentGap=0, MaxGap=0.
func TestGapAnalysis(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 42}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 3, [5]int{1, 2, 3, 4, 6}, [2]int{1, 2}),
		makeDraw(2024, 1, 4, [5]int{1, 2, 3, 4, 7}, [2]int{1, 2}),
		makeDraw(2024, 1, 5, [5]int{1, 2, 3, 4, 8}, [2]int{1, 2}),
	}

	got := GapAnalysis(draws)

	// Index by number for the assertions.
	byN := make(map[int]GapStat, len(got))
	for _, gs := range got {
		byN[gs.N] = gs
	}

	if gs, ok := byN[42]; !ok {
		t.Errorf("number 42 missing from result")
	} else {
		if gs.LastSeen != 0 {
			t.Errorf("42 LastSeen = %d, want 0", gs.LastSeen)
		}
		if gs.CurrentGap != 4 {
			t.Errorf("42 CurrentGap = %d, want 4", gs.CurrentGap)
		}
		if gs.MaxGap != 4 {
			t.Errorf("42 MaxGap = %d, want 4", gs.MaxGap)
		}
	}
	if gs, ok := byN[1]; !ok {
		t.Errorf("number 1 missing from result")
	} else {
		// Number 1 appears in every draw (indices 0..4), so consecutive
		// gaps are 1 each and MaxGap == 1.
		if gs.LastSeen != 4 || gs.CurrentGap != 0 || gs.MaxGap != 1 {
			t.Errorf("1 = %+v, want LastSeen=4 CurrentGap=0 MaxGap=1", gs)
		}
	}
	if gs, ok := byN[8]; !ok {
		t.Errorf("number 8 missing from result")
	} else {
		if gs.LastSeen != 4 || gs.CurrentGap != 0 {
			t.Errorf("8 = %+v, want LastSeen=4 CurrentGap=0", gs)
		}
	}

	// Output is sorted by N ascending.
	for i := 1; i < len(got); i++ {
		if got[i].N < got[i-1].N {
			t.Errorf("output not sorted by N at i=%d: %d < %d", i, got[i].N, got[i-1].N)
		}
	}
}

// TestGapAnalysis_RecurringGaps verifies MaxGap tracking across
// multiple appearances.
//
// Fixture (5 draws):
//   0: 1, ...
//   1: 1, ...   <- gap 1
//   2: ...      <- no 1
//   3: 1, ...   <- gap 2
//   4: ...      <- no 1
//
// CurrentGap for 1 = 1, MaxGap for 1 = 2.
func TestGapAnalysis_RecurringGaps(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{1, 6, 7, 8, 9}, [2]int{1, 2}),
		makeDraw(2024, 1, 3, [5]int{2, 3, 4, 5, 6}, [2]int{1, 2}),
		makeDraw(2024, 1, 4, [5]int{1, 7, 8, 9, 10}, [2]int{1, 2}),
		makeDraw(2024, 1, 5, [5]int{2, 3, 4, 5, 6}, [2]int{1, 2}),
	}

	got := GapAnalysis(draws)
	var one GapStat
	for _, gs := range got {
		if gs.N == 1 {
			one = gs
		}
	}
	if one.LastSeen != 3 {
		t.Errorf("1 LastSeen = %d, want 3", one.LastSeen)
	}
	if one.CurrentGap != 1 {
		t.Errorf("1 CurrentGap = %d, want 1", one.CurrentGap)
	}
	if one.MaxGap != 2 {
		t.Errorf("1 MaxGap = %d, want 2", one.MaxGap)
	}
}

// TestRecencyWeights checks three invariants on a 5-draw corpus:
//   1) the weights sum to 1.0
//   2) the weights are monotonically non-decreasing from oldest to newest
//   3) with halfLife = 2 the exact weights are computable:
//        age 4 -> 2^-2 = 0.25
//        age 3 -> 2^-1.5 ≈ 0.353553
//        age 2 -> 2^-1   = 0.5
//        age 1 -> 2^-0.5 ≈ 0.707107
//        age 0 -> 2^0    = 1
//      sum  ≈ 2.810660
//      normalized weights follow.
func TestRecencyWeights(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{6, 7, 8, 9, 10}, [2]int{1, 2}),
		makeDraw(2024, 1, 3, [5]int{11, 12, 13, 14, 15}, [2]int{1, 2}),
		makeDraw(2024, 1, 4, [5]int{16, 17, 18, 19, 20}, [2]int{1, 2}),
		makeDraw(2024, 1, 5, [5]int{21, 22, 23, 24, 25}, [2]int{1, 2}),
	}

	w := RecencyWeights(draws, 2.0)
	if len(w) != 5 {
		t.Fatalf("got %d weights, want 5", len(w))
	}

	// 1) Sum to 1.
	var sum float64
	for _, v := range w {
		sum += v
	}
	approxEqual(t, "sum", sum, 1.0, 1e-9)

	// 2) Monotonic non-decreasing (older -> newer).
	for i := 1; i < len(w); i++ {
		if w[i] < w[i-1] {
			t.Errorf("weights not non-decreasing: w[%d]=%v < w[%d]=%v",
				i, w[i], i-1, w[i-1])
		}
	}

	// 3) The newest draw has the largest weight.
	if w[len(w)-1] <= w[0] {
		t.Errorf("newest weight %v should exceed oldest %v", w[len(w)-1], w[0])
	}

	// 4) Spot-check a ratio: with halfLife=2, the ratio between the
	//    oldest and the newest draw must be exactly 0.25 (because the
	//    exponential is normalised identically for numerator and
	//    denominator).
	ratio := w[0] / w[len(w)-1]
	approxEqual(t, "oldest/newest ratio", ratio, 0.25, 1e-9)
}

// TestRecencyWeights_HalfLifeControlsDecay verifies that larger
// halfLife values produce flatter weight distributions, i.e. the
// ratio between the oldest and newest weight grows towards 1 as
// halfLife grows towards infinity.
func TestRecencyWeights_HalfLifeControlsDecay(t *testing.T) {
	draws := make([]model.Draw, 10)
	for i := range draws {
		draws[i] = makeDraw(2024, 1, i+1, [5]int{i + 1, i + 2, i + 3, i + 4, i + 5}, [2]int{1, 2})
	}

	short := RecencyWeights(draws, 1.0) // aggressive decay
	long := RecencyWeights(draws, 100.0) // gentle decay

	// Both must sum to 1.
	for name, w := range map[string][]float64{"short": short, "long": long} {
		var s float64
		for _, v := range w {
			s += v
		}
		approxEqual(t, name+" sum", s, 1.0, 1e-9)
	}

	// The ratio oldest/newest must be smaller with short halfLife than
	// with long halfLife (i.e. short decays more aggressively).
	shortRatio := short[0] / short[len(short)-1]
	longRatio := long[0] / long[len(long)-1]
	if shortRatio >= longRatio {
		t.Errorf("short ratio %v should be < long ratio %v", shortRatio, longRatio)
	}

	// And a halfLife of 1 across 10 draws must give a ratio of exactly
	// 2^-9 (oldest is 9 half-lives older than newest).
	approxEqual(t, "short ratio", shortRatio, math.Pow(0.5, 9), 1e-9)
}

// TestRecencyWeights_EdgeCases covers halfLife <= 0 and empty input.
func TestRecencyWeights_EdgeCases(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		w := RecencyWeights(nil, 1.0)
		if w != nil {
			t.Errorf("expected nil for empty input, got %v", w)
		}
	})
	t.Run("zero halfLife", func(t *testing.T) {
		draws := []model.Draw{
			makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
			makeDraw(2024, 1, 2, [5]int{6, 7, 8, 9, 10}, [2]int{1, 2}),
			makeDraw(2024, 1, 3, [5]int{11, 12, 13, 14, 15}, [2]int{1, 2}),
		}
		w := RecencyWeights(draws, 0)
		if len(w) != 3 {
			t.Fatalf("got %d weights, want 3", len(w))
		}
		var sum float64
		for i, v := range w {
			sum += v
			if i < 2 && v != 0 {
				t.Errorf("w[%d] = %v, want 0 (halfLife=0 collapses to newest)", i, v)
			}
		}
		approxEqual(t, "zero-halfLife sum", sum, 1.0, 1e-9)
		if w[2] != 1 {
			t.Errorf("w[2] = %v, want 1", w[2])
		}
	})
	t.Run("negative halfLife", func(t *testing.T) {
		draws := []model.Draw{
			makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
			makeDraw(2024, 1, 2, [5]int{6, 7, 8, 9, 10}, [2]int{1, 2}),
		}
		w := RecencyWeights(draws, -5)
		if w[0] != 0 || w[1] != 1 {
			t.Errorf("negative halfLife: got %v, want [0, 1]", w)
		}
	})
}

// TestPairCorrelations_EmptyAndSmall guards the documented edge
// cases: empty input and a corpus of size 1 produce no pairs.
func TestPairCorrelations_EmptyAndSmall(t *testing.T) {
	if got := PairCorrelations(nil, 1); len(got) != 0 {
		t.Errorf("empty input: got %d pairs, want 0", len(got))
	}
	one := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
	}
	if got := PairCorrelations(one, 1); len(got) != 0 {
		t.Errorf("1-draw input: got %d pairs, want 0", len(got))
	}
}

// TestHotColdNumbers_EdgeCases verifies behaviour with empty input
// and with a recentWindow that exceeds the corpus size.
func TestHotColdNumbers_EdgeCases(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		hot, cold := HotColdNumbers(nil, 3)
		if len(hot) != 0 || len(cold) != 0 {
			t.Errorf("empty input: got hot=%d cold=%d, want 0/0", len(hot), len(cold))
		}
	})
	t.Run("window exceeds corpus", func(t *testing.T) {
		draws := []model.Draw{
			makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
			makeDraw(2024, 1, 2, [5]int{1, 2, 3, 4, 6}, [2]int{1, 2}),
		}
		// window=10, corpus=2 -> recent = all, baseline = empty.
		// Ratio should be +Inf for numbers with RecentCount > 0.
		hot, _ := HotColdNumbers(draws, 10)
		if len(hot) == 0 {
			t.Fatalf("expected hot entries, got none")
		}
		for _, ns := range hot {
			if !math.IsInf(ns.Ratio, 1) {
				t.Errorf("number %d: Ratio = %v, want +Inf (no baseline)", ns.N, ns.Ratio)
			}
			if ns.BaselineRate != 0 {
				t.Errorf("number %d: BaselineRate = %v, want 0", ns.N, ns.BaselineRate)
			}
		}
	})
	t.Run("zero window", func(t *testing.T) {
		draws := []model.Draw{
			makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		}
		hot, cold := HotColdNumbers(draws, 0)
		if len(hot) != 0 || len(cold) != 0 {
			t.Errorf("zero window: got hot=%d cold=%d, want 0/0", len(hot), len(cold))
		}
	})
}

// silence unused import warnings if a future refactor removes time.
var _ = time.Time{}
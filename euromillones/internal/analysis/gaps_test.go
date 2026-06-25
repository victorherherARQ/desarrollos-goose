package analysis

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestComputeGaps_Example reproduces the textbook example
// from the FASE G brief: [7, 13, 39, 47, 50] -> [6, 26, 8, 3].
func TestComputeGaps_Example(t *testing.T) {
	d := makeDraw(2024, 1, 1, [5]int{7, 13, 39, 47, 50}, [2]int{1, 2})
	got := ComputeGaps(d)
	want := []int{6, 26, 8, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ComputeGaps([7,13,39,47,50]) = %v, want %v", got, want)
	}
}

// TestComputeGaps_UnsortedInput verifies that the function
// returns the gaps of the *sorted* numbers even if the
// input draw is stored in arbitrary order. (model.Draw
// numbers are stored sorted by convention, but the
// function should still work if a fixture misorders them.)
func TestComputeGaps_UnsortedInput(t *testing.T) {
	d := model.Draw{
		Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		N1:   50, N2: 39, N3: 13, N4: 7, N5: 47,
		S1:   1, S2: 2,
	}
	got := ComputeGaps(d)
	want := []int{6, 26, 8, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ComputeGaps (unsorted input) = %v, want %v", got, want)
	}
}

// TestAllGaps_Flatten checks that AllGaps returns exactly
// 4 * len(draws) gaps and that they match ComputeGaps
// applied draw-by-draw.
func TestAllGaps_Flatten(t *testing.T) {
	var draws []model.Draw
	draws = append(draws, makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}))
	draws = append(draws, makeDraw(2024, 1, 2, [5]int{1, 5, 10, 20, 30}, [2]int{1, 2}))
	draws = append(draws, makeDraw(2024, 1, 3, [5]int{7, 13, 39, 47, 50}, [2]int{1, 2}))
	all := AllGaps(draws)
	if len(all) != 3*GapsPerDraw {
		t.Fatalf("len(AllGaps) = %d, want %d", len(all), 3*GapsPerDraw)
	}
	// Spot-check: third draw gaps should be at offset 8..11.
	want := []int{6, 26, 8, 3}
	for i, w := range want {
		if all[8+i] != w {
			t.Fatalf("all[%d] = %d, want %d", 8+i, all[8+i], w)
		}
	}
}

// TestGapHistogram_Bins verifies that the histogram has the
// correct bin structure and that the total count equals the
// number of gaps (4 per draw).
//
// With binSize=5 and universe=50 the histogram has 10 bins
// covering [0,4], [5,9], ..., [45,+∞); the last bin is
// marked open-ended (Hi = -1).
func TestGapHistogram_Bins(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 5; i++ {
		draws = append(draws, makeDraw(2024, 1, 1+i,
			[5]int{1, 2, 3, 4, 5}, [2]int{1, 2})) // gaps = [1,1,1,1]
	}
	hist := GapHistogram(draws, 5)
	if len(hist) != model.MaxNumber/5 {
		t.Fatalf("histogram has %d bins, want %d", len(hist), model.MaxNumber/5)
	}
	// First bin should capture all 20 gaps (1 each).
	if hist[0].Lo != 0 || hist[0].Hi != 4 {
		t.Fatalf("hist[0].Lo/Hi = %d/%d, want 0/4", hist[0].Lo, hist[0].Hi)
	}
	if hist[0].Count != 5*4 {
		t.Fatalf("hist[0].Count = %d, want %d", hist[0].Count, 5*4)
	}
	// Last bin is open-ended.
	if hist[len(hist)-1].Hi != -1 {
		t.Fatalf("last bin Hi = %d, want -1 (open-ended)", hist[len(hist)-1].Hi)
	}
	// Total counts.
	total := 0
	for _, b := range hist {
		total += b.Count
	}
	if total != 5*4 {
		t.Fatalf("total bin count = %d, want %d", total, 5*4)
	}
}

// TestGapHistogram_Empty ensures that an empty corpus
// returns a single empty bin so callers can render the
// histogram without a nil check.
func TestGapHistogram_Empty(t *testing.T) {
	hist := GapHistogram(nil, 5)
	if len(hist) == 0 {
		t.Fatalf("histogram for nil corpus should be non-empty")
	}
	if hist[0].Count != 0 {
		t.Fatalf("histogram for nil corpus should have count=0")
	}
}

// TestGapStatistics_KnownValues exercises the seven-number
// summary on a small fixture with a closed-form answer:
//
//	gaps = [1, 1, 1, 1] for five draws => 20 gaps all = 1.
//
//	mean = 1, std = 0, median = 1, q25 = 1, q75 = 1,
//	min = max = 1.
func TestGapStatistics_KnownValues(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 5; i++ {
		draws = append(draws, makeDraw(2024, 1, 1+i,
			[5]int{1, 2, 3, 4, 5}, [2]int{1, 2}))
	}
	s := GapStatistics(draws)
	if math.Abs(s.Mean-1) > 1e-12 {
		t.Errorf("mean = %v, want 1", s.Mean)
	}
	if s.Std != 0 {
		t.Errorf("std = %v, want 0", s.Std)
	}
	if math.Abs(s.Median-1) > 1e-12 {
		t.Errorf("median = %v, want 1", s.Median)
	}
	if s.Min != 1 || s.Max != 1 {
		t.Errorf("min/max = %v/%v, want 1/1", s.Min, s.Max)
	}
	if math.Abs(s.Q25-1) > 1e-12 || math.Abs(s.Q75-1) > 1e-12 {
		t.Errorf("q25/q75 = %v/%v, want 1/1", s.Q25, s.Q75)
	}
}

// TestDrawRange checks that the per-draw range is the
// difference between the largest and smallest numbers.
func TestDrawRange(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),     // range = 4
		makeDraw(2024, 1, 2, [5]int{7, 13, 39, 47, 50}, [2]int{1, 2}), // range = 43
		makeDraw(2024, 1, 3, [5]int{10, 20, 30, 40, 50}, [2]int{1, 2}), // range = 40
	}
	got := DrawRange(draws)
	want := []int{4, 43, 40}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DrawRange = %v, want %v", got, want)
	}
}

// TestMinMaxGapPerDraw checks the per-draw min / max gap.
func TestMinMaxGapPerDraw(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),     // gaps [1,1,1,1]
		makeDraw(2024, 1, 2, [5]int{7, 13, 39, 47, 50}, [2]int{1, 2}), // gaps [6,26,8,3]
	}
	mins := MinGapPerDraw(draws)
	maxs := MaxGapPerDraw(draws)
	if !reflect.DeepEqual(mins, []int{1, 3}) {
		t.Errorf("MinGapPerDraw = %v, want [1, 3]", mins)
	}
	if !reflect.DeepEqual(maxs, []int{1, 26}) {
		t.Errorf("MaxGapPerDraw = %v, want [1, 26]", maxs)
	}
}

// TestChiSquaredGaps_Uniform feeds a "uniform" gap
// distribution (every gap = 5) into the chi-squared test and
// verifies the statistic is non-negative, df matches the
// number of closed bins (MaxNumber/binSize - 1) and the
// p-value is finite.
//
// Note: the "uniform in [1, 50]" fixture concentrates every
// gap in the [0,4] closed bin so chi-squared is *not* small
// in absolute terms; we only assert the structural properties.
func TestChiSquaredGaps_Uniform(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 50; i++ {
		// Gaps of size 5 (e.g. 1, 6, 11, 16, 21).
		base := 1 + 5*(i%10)
		draws = append(draws, makeDraw(2024, 1, 1+i%28,
			[5]int{base, base + 5, base + 10, base + 15, base + 20},
			[2]int{1, 2}))
	}
	chi2, df, p := ChiSquaredGaps(draws, 5)
	if chi2 < 0 {
		t.Errorf("chi² = %v, want >= 0", chi2)
	}
	// Closed bins = 50/5 - 1 = 9; df = closed - 1 = 8.
	wantDF := model.MaxNumber/5 - 2
	if df != wantDF {
		t.Errorf("df = %d, want %d", df, wantDF)
	}
	if math.IsNaN(p) {
		t.Errorf("p = NaN, want finite")
	}
}

// TestChiSquaredGaps_Empty verifies that an empty corpus
// returns the neutral triple (0, 0, 1).
func TestChiSquaredGaps_Empty(t *testing.T) {
	chi2, df, p := ChiSquaredGaps(nil, 5)
	if chi2 != 0 || df != 0 || p != 1 {
		t.Errorf("empty corpus chi²/df/p = %v/%d/%v, want 0/0/1", chi2, df, p)
	}
}

// TestKSGapsExponential_OnRealistic verifies that the
// exponential KS test returns a finite D and p-value on a
// realistic-looking corpus. The exact values depend on the
// fixture; we just check finiteness.
func TestKSGapsExponential_OnRealistic(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 100; i++ {
		base := 1 + (i*7)%40
		draws = append(draws, makeDraw(2024, 1, 1+i%28,
			[5]int{base, base + 1, base + 3, base + 7, base + 15},
			[2]int{1, 2}))
	}
	D, p := KSGapsExponential(draws)
	if math.IsNaN(D) || math.IsNaN(p) {
		t.Errorf("KS exponential: D=%v p=%v, want finite", D, p)
	}
	if D < 0 || D > 1 {
		t.Errorf("KS D = %v, want in [0, 1]", D)
	}
}

// TestKSGapsGeometric_OnRealistic mirrors the exponential
// KS test but against the discrete geometric null.
func TestKSGapsGeometric_OnRealistic(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 100; i++ {
		base := 1 + (i*11)%40
		draws = append(draws, makeDraw(2024, 1, 1+i%28,
			[5]int{base, base + 2, base + 5, base + 9, base + 14},
			[2]int{1, 2}))
	}
	D, p := KSGapsGeometric(draws)
	if math.IsNaN(D) || math.IsNaN(p) {
		t.Errorf("KS geometric: D=%v p=%v, want finite", D, p)
	}
	if D < 0 || D > 1 {
		t.Errorf("KS D = %v, want in [0, 1]", D)
	}
}

// TestAutocorrGaps_Lag0 verifies the canonical self-
// correlation: lag=0 -> 1.
func TestAutocorrGaps_Lag0(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{1, 5, 10, 20, 30}, [2]int{1, 2}),
	}
	if r := AutocorrGaps(draws, 0); math.Abs(r-1) > 1e-12 {
		t.Errorf("AutocorrGaps(lag=0) = %v, want 1", r)
	}
}

// TestAutocorrGaps_LagOutOfRange verifies that lag >= 4
// returns 0 (the per-draw gap series is too short).
func TestAutocorrGaps_LagOutOfRange(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
	}
	if r := AutocorrGaps(draws, GapsPerDraw); r != 0 {
		t.Errorf("AutocorrGaps(lag=%d) = %v, want 0", GapsPerDraw, r)
	}
}

// TestSmallGapFrequency verifies that the fraction of
// "draws with at least one gap <= threshold" matches the
// hand-counted answer for a small fixture.
//
// Note: in a valid draw gaps are >= 1 (sorted distinct
// integers), so threshold=0 -> 0 and threshold=large ->
// close to 1.
func TestSmallGapFrequency(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),     // gaps [1,1,1,1] -> small (<=5)
		makeDraw(2024, 1, 2, [5]int{1, 5, 10, 20, 30}, [2]int{1, 2}), // gaps [4,5,10,10] -> small (<=5)
		makeDraw(2024, 1, 3, [5]int{1, 10, 20, 30, 40}, [2]int{1, 2}), // gaps [9,10,10,10] -> NOT small (<=5)
	}
	if got := SmallGapFrequency(draws, 5); math.Abs(got-2.0/3.0) > 1e-12 {
		t.Errorf("SmallGapFrequency(thr=5) = %v, want 0.6667", got)
	}
	// Threshold = 0: gaps are >= 1, so the answer is 0.
	if got := SmallGapFrequency(draws, 0); got != 0 {
		t.Errorf("SmallGapFrequency(thr=0) = %v, want 0", got)
	}
	// Threshold = 100 covers every gap.
	if got := SmallGapFrequency(draws, 100); math.Abs(got-1.0) > 1e-12 {
		t.Errorf("SmallGapFrequency(thr=100) = %v, want 1.0", got)
	}
}

// TestCorrelationGapVsSum checks that the correlation is
// in [-1, 1] and finite for a deterministic fixture. The
// exact value depends on the fixture; we just verify the
// function does not panic and the result is in range.
func TestCorrelationGapVsSum(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),   // min_gap=1, sum=15
		makeDraw(2024, 1, 2, [5]int{1, 5, 10, 20, 30}, [2]int{1, 2}), // min_gap=4, sum=66
		makeDraw(2024, 1, 3, [5]int{1, 10, 20, 30, 40}, [2]int{1, 2}), // min_gap=9, sum=101
		makeDraw(2024, 1, 4, [5]int{1, 11, 21, 31, 41}, [2]int{1, 2}), // min_gap=10, sum=105
	}
	r := CorrelationGapVsSum(draws)
	if math.IsNaN(r) || r < -1 || r > 1 {
		t.Errorf("CorrelationGapVsSum = %v, want in [-1, 1]", r)
	}
}

// TestCorrelationRangeVsSum mirrors TestCorrelationGapVsSum
// for the (range, sum) correlation.
//
// The fixture is monotonically increasing in both range and
// sum, so Pearson correlation is high (≥ 0.99). We tolerate
// 1e-3 since the fixture is short and Pearson is not exact.
func TestCorrelationRangeVsSum(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),     // range=4,  sum=15
		makeDraw(2024, 1, 2, [5]int{1, 5, 10, 20, 30}, [2]int{1, 2}), // range=29, sum=66
		makeDraw(2024, 1, 3, [5]int{1, 10, 20, 30, 40}, [2]int{1, 2}), // range=39, sum=101
		makeDraw(2024, 1, 4, [5]int{1, 11, 21, 31, 41}, [2]int{1, 2}), // range=40, sum=105
	}
	r := CorrelationRangeVsSum(draws)
	if math.IsNaN(r) || r < -1 || r > 1 {
		t.Errorf("CorrelationRangeVsSum = %v, want in [-1, 1]", r)
	}
	if r < 0.99 {
		t.Errorf("CorrelationRangeVsSum = %v, want >= 0.99", r)
	}
}

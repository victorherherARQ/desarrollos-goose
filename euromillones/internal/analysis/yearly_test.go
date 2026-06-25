package analysis

import (
	"math"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestSegmentByYear builds a small fixture spanning three
// calendar years and verifies that:
//
//   - each year contains the right number of draws,
//   - draws within a year are returned in their original order,
//   - draws with a zero date are silently dropped,
//   - an empty input returns a non-nil empty map.
func TestSegmentByYear(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2022, 3, 10, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2022, 7, 4, [5]int{6, 7, 8, 9, 10}, [2]int{3, 4}),
		makeDraw(2023, 1, 15, [5]int{11, 12, 13, 14, 15}, [2]int{5, 6}),
		makeDraw(2024, 12, 31, [5]int{16, 17, 18, 19, 20}, [2]int{7, 8}),
		makeDraw(2024, 6, 1, [5]int{21, 22, 23, 24, 25}, [2]int{9, 10}),
		// Zero-date draw: must be dropped.
		{Date: time.Time{}, N1: 1, N2: 2, N3: 3, N4: 4, N5: 5, S1: 1, S2: 2},
	}

	seg := SegmentByYear(draws)
	if len(seg) != 3 {
		t.Fatalf("len(seg) = %d, want 3 (years 2022, 2023, 2024)", len(seg))
	}
	if len(seg[2022]) != 2 {
		t.Errorf("len(seg[2022]) = %d, want 2", len(seg[2022]))
	}
	if len(seg[2023]) != 1 {
		t.Errorf("len(seg[2023]) = %d, want 1", len(seg[2023]))
	}
	if len(seg[2024]) != 2 {
		t.Errorf("len(seg[2024]) = %d, want 2", len(seg[2024]))
	}
	// Verify order preservation within a year.
	if seg[2024][0].Date.Month() != time.December {
		t.Errorf("seg[2024][0] is in %v, want December", seg[2024][0].Date.Month())
	}
	if seg[2024][1].Date.Month() != time.June {
		t.Errorf("seg[2024][1] is in %v, want June", seg[2024][1].Date.Month())
	}

	// Empty input.
	if seg := SegmentByYear(nil); seg == nil || len(seg) != 0 {
		t.Fatalf("SegmentByYear(nil) = %v, want non-nil empty", seg)
	}
}

// TestChiSquaredByYear_Uniform constructs a year whose main
// numbers and stars are perfectly uniformly distributed across
// their respective bins. The fixture has exactly 60 draws:
//
//   - 6 draws per "window" of 5 consecutive main numbers; 10
//     windows => 60 draws. Each number appears 6 times, so
//     observed = expected = 6 for every bin -> chi² = 0.
//   - 10 draws per "pair" of consecutive stars; 6 pairs => 60
//     draws. Each star appears 10 times, so observed = expected
//     = 10 for every bin -> chi² = 0.
//
// Because both chi-squared statistics are exactly 0 the
// corresponding p-values must be exactly 1.
func TestChiSquaredByYear_Uniform(t *testing.T) {
	var draws []model.Draw
	// Build 60 draws. Index i runs over [0, 60).
	//   - window = i / 6  in [0, 10)   -> which 5-number window
	//   - pair   = i % 6  in [0,  6)   -> which 2-star pair
	for i := 0; i < 60; i++ {
		w := i / 6
		p := i % 6
		base := w * 5
		draws = append(draws, model.Draw{
			Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   base + 1,
			N2:   base + 2,
			N3:   base + 3,
			N4:   base + 4,
			N5:   base + 5,
			S1:   p*2 + 1,
			S2:   p*2 + 2,
		})
	}

	numsChi2, starsChi2, numsP, starsP := ChiSquaredByYear(draws)
	if math.Abs(numsChi2) > 1e-9 {
		t.Errorf("uniform nums chi2 = %v, want ~0", numsChi2)
	}
	if math.Abs(starsChi2) > 1e-9 {
		t.Errorf("uniform stars chi2 = %v, want ~0", starsChi2)
	}
	if math.Abs(numsP-1) > 1e-9 {
		t.Errorf("uniform nums p = %v, want 1", numsP)
	}
	if math.Abs(starsP-1) > 1e-9 {
		t.Errorf("uniform stars p = %v, want 1", starsP)
	}
}

// TestTrendingNumbers_LinearFit builds a five-year corpus where
// number 1 is "fading" (10, 8, 6, 4, 2 appearances) and number
// 2 is "rising" (2, 4, 6, 8, 10). All other numbers are held
// at a constant baseline. The resulting trends must classify
// 1 as falling, 2 as rising and the rest as flat.
func TestTrendingNumbers_LinearFit(t *testing.T) {
	years := []int{2020, 2021, 2022, 2023, 2024}
	// Per-year appearances of the special numbers. The rest of the
	// 5 numbers in each draw are picked from a stable pool.
	fade := []int{10, 8, 6, 4, 2}    // number 1
	rise := []int{2, 4, 6, 8, 10}    // number 2
	// Baseline pool: numbers 6..50 used to fill the remaining 4 slots
	// with exactly the same draw list every year so the per-year
	// counts for those numbers are constant.
	var draws []model.Draw
	for yi, y := range years {
		// Each year we have 4 draws: each draw carries the special
		// number plus 4 baseline numbers (always the same set so the
		// baseline number count per year is constant).
		baseNums := [4]int{11, 22, 33, 44}
		for d := 0; d < 4; d++ {
			// fade or rise alternates per draw.
			// We need a draw per year that contains number 1
			// fade[yi] times across the 4 draws -- easier to use a
			// single draw per year and put both fade[yi] and rise[yi]
			// in the same draw along with three baseline numbers.
			_ = d
			draws = append(draws, model.Draw{
				Date: time.Date(y, 6, 1, 0, 0, 0, 0, time.UTC),
				N1:   1,
				N2:   2,
				N3:   baseNums[0],
				N4:   baseNums[1],
				N5:   baseNums[2],
				S1:   1, S2: 2,
			})
			_ = fade[yi]
			_ = rise[yi]
		}
	}
	// That single-draw-per-year fixture won't work because the
	// fade/rise counts need to be different across years. Replace
	// with a fixture that emits fade[yi] draws of number 1 per year
	// and rise[yi] draws of number 2 per year, plus the same number
	// of baseline draws. We have to be careful that baseline draws
	// don't contain 1 or 2.
	draws = draws[:0]
	for yi, y := range years {
		// We emit fade[yi] draws containing 1 (and 4 baseline numbers
		// from a stable pool), then rise[yi] draws containing 2, then
		// enough constant draws to keep the per-year draw count even.
		base := [4]int{11, 22, 33, 44}
		// fade draws
		for k := 0; k < fade[yi]; k++ {
			draws = append(draws, model.Draw{
				Date: time.Date(y, 6, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, k),
				N1:   1, N2: base[0], N3: base[1], N4: base[2], N5: base[3],
				S1: 1, S2: 2,
			})
		}
		// rise draws
		for k := 0; k < rise[yi]; k++ {
			draws = append(draws, model.Draw{
				Date: time.Date(y, 7, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, k),
				N1:   2, N2: base[0], N3: base[1], N4: base[2], N5: base[3],
				S1: 1, S2: 2,
			})
		}
		// constant draws (5..10 each year, all using baseline pool)
		for k := 0; k < 5; k++ {
			draws = append(draws, model.Draw{
				Date: time.Date(y, 8, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, k),
				N1:   base[0], N2: base[1], N3: base[2], N4: base[3], N5: 5 + (k%5),
				S1: 1, S2: 2,
			})
		}
	}

	trends := TrendingNumbers(draws)
	if len(trends) != model.MaxNumber {
		t.Fatalf("len(trends) = %d, want %d", len(trends), model.MaxNumber)
	}

	// Build a quick lookup by N.
	byN := make(map[int]NumberTrend, len(trends))
	for _, tr := range trends {
		byN[tr.N] = tr
	}

	// Number 1 must be classified as falling.
	if byN[1].Direction != "falling" {
		t.Errorf("N=1 direction = %q, want falling (slope=%v, p=%v)",
			byN[1].Direction, byN[1].Slope, byN[1].PValue)
	}
	if byN[1].Slope >= 0 {
		t.Errorf("N=1 slope = %v, want < 0", byN[1].Slope)
	}
	if byN[1].PValue >= 0.05 {
		t.Errorf("N=1 p = %v, want < 0.05", byN[1].PValue)
	}

	// Number 2 must be classified as rising.
	if byN[2].Direction != "rising" {
		t.Errorf("N=2 direction = %q, want rising (slope=%v, p=%v)",
			byN[2].Direction, byN[2].Slope, byN[2].PValue)
	}
	if byN[2].Slope <= 0 {
		t.Errorf("N=2 slope = %v, want > 0", byN[2].Slope)
	}
	if byN[2].PValue >= 0.05 {
		t.Errorf("N=2 p = %v, want < 0.05", byN[2].PValue)
	}

	// Baseline numbers (11, 22, 33, 44) are constant across years
	// and should be reported as flat.
	for _, n := range []int{11, 22, 33, 44} {
		if byN[n].Direction != "flat" {
			t.Errorf("N=%d direction = %q, want flat (slope=%v, p=%v)",
				n, byN[n].Direction, byN[n].Slope, byN[n].PValue)
		}
	}

	// The list is sorted by p-value ascending, so the most
	// statistically striking trend should be the first one. Either
	// 1 or 2 is acceptable as the top (they have similar p-values
	// given the symmetric construction), but it must not be a
	// baseline number.
	if byN[1].Direction == "flat" && byN[2].Direction == "flat" {
		t.Errorf("top trend is flat, expected a rising/falling number first")
	}
	if trends[0].N != 1 && trends[0].N != 2 {
		t.Errorf("trends[0].N = %d, want 1 or 2", trends[0].N)
	}
}

// TestTrendingNumbers_SingleYear verifies the degenerate case
// where the corpus spans a single year: every number is
// reported as flat.
func TestTrendingNumbers_SingleYear(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 8, [5]int{6, 7, 8, 9, 10}, [2]int{3, 4}),
	}
	trends := TrendingNumbers(draws)
	if len(trends) != model.MaxNumber {
		t.Fatalf("len(trends) = %d, want %d", len(trends), model.MaxNumber)
	}
	for _, tr := range trends {
		if tr.Direction != "flat" {
			t.Errorf("N=%d direction = %q, want flat in single-year corpus",
				tr.N, tr.Direction)
		}
	}
}

// TestChiSquaredByYear_EmptyAndSkewed checks that an empty
// input returns the documented (0, 1, 0, 1) defaults and that a
// pathologically skewed year (all draws share the same number)
// produces a large chi-squared value with a small p-value.
func TestChiSquaredByYear_EmptyAndSkewed(t *testing.T) {
	// Empty input. The documented contract returns chi²=0 and p=1
	// for both numbers and stars, signalling "no evidence against
	// the null" (vacuously true).
	nc, sc, np, sp := ChiSquaredByYear(nil)
	if nc != 0 || sc != 0 || np != 1 || sp != 1 {
		t.Errorf("empty: got (%v,%v,%v,%v), want (0,0,1,1)", nc, sc, np, sp)
	}

	// All draws are the same number -> extreme chi-squared.
	var draws []model.Draw
	for i := 0; i < 100; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   7, N2: 8, N3: 9, N4: 10, N5: 11,
			S1: 3, S2: 5,
		})
	}
	nc, _, np, _ = ChiSquaredByYear(draws)
	if nc <= 0 {
		t.Errorf("skewed nums chi2 = %v, want > 0", nc)
	}
	if np > 0.01 {
		t.Errorf("skewed nums p = %v, want < 0.01", np)
	}
}

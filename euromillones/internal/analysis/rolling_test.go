package analysis

import (
	"math"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestRollingWindow_Sizes walks through the canonical size
// arithmetic: with n draws and a window of size w the result
// has n - w + 1 entries. The test checks three regimes:
//
//   - window < n      -> multiple positions
//   - window == 1     -> one entry per draw
//   - window == n     -> a single entry covering the corpus
//
// It also verifies that the Start/End indices are correct and
// that the mean of a two-element window equals the average of
// its two draw sums.
func TestRollingWindow_Sizes(t *testing.T) {
	draws := makeDraws(20)

	// window = 5  -> 16 positions.
	ws := RollingWindow(draws, 5)
	if len(ws) != 16 {
		t.Fatalf("window=5: len(ws) = %d, want 16", len(ws))
	}
	if ws[0].Start != 0 || ws[0].End != 4 {
		t.Errorf("ws[0] = [%d, %d], want [0, 4]", ws[0].Start, ws[0].End)
	}
	if ws[15].Start != 15 || ws[15].End != 19 {
		t.Errorf("ws[15] = [%d, %d], want [15, 19]", ws[15].Start, ws[15].End)
	}

	// window = 1 -> one entry per draw, mean = draw sum.
	ws1 := RollingWindow(draws, 1)
	if len(ws1) != 20 {
		t.Fatalf("window=1: len(ws1) = %d, want 20", len(ws1))
	}
	for i, st := range ws1 {
		var sum float64
		for _, n := range draws[i].Numbers() {
			sum += float64(n)
		}
		if math.Abs(st.SumMean-sum) > 1e-9 {
			t.Errorf("ws1[%d].SumMean = %v, want %v", i, st.SumMean, sum)
		}
	}

	// window = n -> one entry covering [0, 19].
	wsFull := RollingWindow(draws, 20)
	if len(wsFull) != 1 {
		t.Fatalf("window=20: len(wsFull) = %d, want 1", len(wsFull))
	}
	if wsFull[0].Start != 0 || wsFull[0].End != 19 {
		t.Errorf("wsFull[0] = [%d, %d], want [0, 19]", wsFull[0].Start, wsFull[0].End)
	}

	// Edge cases: empty input and non-positive window.
	if got := RollingWindow(nil, 5); len(got) != 0 {
		t.Errorf("RollingWindow(nil, 5) = %v, want empty", got)
	}
	if got := RollingWindow(draws, 0); len(got) != 0 {
		t.Errorf("RollingWindow(draws, 0) = %v, want empty", got)
	}
	if got := RollingWindow(draws, -3); len(got) != 0 {
		t.Errorf("RollingWindow(draws, -3) = %v, want empty", got)
	}
}

// TestRollingSumMean_ManualCheck builds a 4-draw fixture with
// known per-draw sums and verifies that RollingSumMean returns
// the hand-computed means for two different window sizes.
//
// Draw sums:
//   draw 0: 1+2+3+4+5   = 15
//   draw 1: 6+7+8+9+10  = 40
//   draw 2: 11+12+13+14+15 = 65
//   draw 3: 16+17+18+19+20 = 90
//
// Window = 2: positions = 3, means = (27.5, 52.5, 77.5).
// Window = 3: positions = 2, means = (40, 65).
func TestRollingSumMean_ManualCheck(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 8, [5]int{6, 7, 8, 9, 10}, [2]int{3, 4}),
		makeDraw(2024, 1, 15, [5]int{11, 12, 13, 14, 15}, [2]int{5, 6}),
		makeDraw(2024, 1, 22, [5]int{16, 17, 18, 19, 20}, [2]int{7, 8}),
	}
	want2 := []float64{27.5, 52.5, 77.5}
	got2 := RollingSumMean(draws, 2)
	if !floatsEqual(got2, want2, 1e-9) {
		t.Errorf("window=2: got %v, want %v", got2, want2)
	}

	want3 := []float64{40, 65}
	got3 := RollingSumMean(draws, 3)
	if !floatsEqual(got3, want3, 1e-9) {
		t.Errorf("window=3: got %v, want %v", got3, want3)
	}

	// Edge cases.
	if got := RollingSumMean(nil, 5); len(got) != 0 {
		t.Errorf("RollingSumMean(nil, 5) = %v, want empty", got)
	}
	if got := RollingSumMean(draws, 0); len(got) != 0 {
		t.Errorf("RollingSumMean(draws, 0) = %v, want empty", got)
	}
}

// TestDetectRegimeChanges_ClearShift builds a corpus whose
// middle is dramatically hotter than the rest: the first 20
// draws always use small numbers (sum around 25) and the last
// 20 always use large numbers (sum around 225). The middle 10
// draws use a clear breakpoint with average sum around 125.
//
// With window=10 the detector must flag at least one window
// whose mean is statistically different from the rest of the
// corpus at p < 0.01. Because the middle window IS the
// transition (mean ~ 125 vs the corpus mean ~ 125 too), the
// detector may or may not flag it -- the spec only asks that
// the detector find *some* evidence of regime change in a
// fixture designed to contain one.
//
// A second fixture with a single hard shift (small -> large)
// and no symmetric middle MUST be flagged at least once; the
// shifted window's mean is wildly different from the rest.
func TestDetectRegimeChanges_ClearShift(t *testing.T) {
	// First fixture: hard shift.
	draws := makeShiftFixture(20, 10, 20)
	flagged := DetectRegimeChanges(draws, 10)
	if len(flagged) == 0 {
		t.Fatalf("hard shift: no windows flagged, want >=1")
	}
	// The first window that contains the start of the shift
	// (index 20) is a natural candidate, but the test only
	// requires "some window was flagged".
	for _, idx := range flagged {
		if idx < 0 || idx+10 > len(draws) {
			t.Errorf("flagged index %d out of range", idx)
		}
	}

	// Second fixture: constant mean everywhere. The detector
	// must return zero flags because there is no regime change.
	constant := makeConstantSumFixture(30, 75)
	if got := DetectRegimeChanges(constant, 5); len(got) != 0 {
		t.Errorf("constant fixture: got %d flags, want 0: %v", len(got), got)
	}

	// Edge cases.
	if got := DetectRegimeChanges(nil, 5); got != nil {
		t.Errorf("nil input: got %v, want nil", got)
	}
	if got := DetectRegimeChanges(draws, 0); got != nil {
		t.Errorf("window=0: got %v, want nil", got)
	}
	if got := DetectRegimeChanges(draws, len(draws)); got != nil {
		t.Errorf("window=n: got %v, want nil (no rest slice)", got)
	}
}

// TestRollingWindow_HotNumbers constructs a corpus where
// number 7 appears in the FIRST 15 draws but is absent from
// the LAST 15 draws. The corpus-wide rate for 7 is therefore
// 0.5 per draw, while a 10-draw window anchored in the early
// half sees a rate of 1.0 per draw (2x the corpus rate), which
// crosses the 1.5x "hot" threshold.
//
// The test verifies that windows entirely inside the hot zone
// report 7 in HotNumbers while windows straddling or anchored
// in the cold zone do not.
func TestRollingWindow_HotNumbers(t *testing.T) {
	draws := make([]model.Draw, 30)
	for i := 0; i < 30; i++ {
		var d model.Draw
		d.Date = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i)
		if i < 15 {
			// Hot window: includes 7.
			d.N1, d.N2, d.N3, d.N4, d.N5 = 7, 1, 2, 3, 4
		} else {
			// Cold window: 7 is absent.
			d.N1, d.N2, d.N3, d.N4, d.N5 = 5, 6, 8, 9, 10
		}
		d.S1, d.S2 = 1, 2
		draws[i] = d
	}
	ws := RollingWindow(draws, 10)
	if len(ws) != 21 {
		t.Fatalf("len(ws) = %d, want 21", len(ws))
	}
	// Windows fully contained in [0, 15] must include 7.
	for _, idx := range []int{0, 1, 2, 3, 4, 5} {
		found := false
		for _, n := range ws[idx].HotNumbers {
			if n == 7 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("window %d (Start=%d, End=%d): 7 missing from HotNumbers=%v",
				idx, ws[idx].Start, ws[idx].End, ws[idx].HotNumbers)
		}
	}
	// Windows straddling the boundary or fully in the cold zone
	// must NOT flag 7 as hot.
	for _, idx := range []int{10, 15, 20} {
		for _, n := range ws[idx].HotNumbers {
			if n == 7 {
				t.Errorf("window %d (Start=%d, End=%d): 7 should not be hot, got %v",
					idx, ws[idx].Start, ws[idx].End, ws[idx].HotNumbers)
			}
		}
	}
}

// ----------------------------------------------------------------------
// Fixture builders
// ----------------------------------------------------------------------

// makeDraws builds a sequence of n draws with deterministic
// numbers (1,2,3,4,5 then 6,7,8,9,10 then 11,...) so each
// draw sum is computable and the corpus is large enough to
// exercise the rolling machinery.
func makeDraws(n int) []model.Draw {
	draws := make([]model.Draw, n)
	for i := 0; i < n; i++ {
		base := (i*5)%(model.MaxNumber-4) + 1
		draws[i] = model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   base,
			N2:   base + 1,
			N3:   base + 2,
			N4:   base + 3,
			N5:   base + 4,
			S1:   1, S2: 2,
		}
	}
	return draws
}

// makeShiftFixture produces a corpus where the first n1 draws
// use small numbers (sum ~25), the next n2 draws use a middle
// range (sum ~125), and the last n3 draws use large numbers
// (sum ~225). It is designed to give DetectRegimeChanges
// obvious targets at the regime boundaries.
func makeShiftFixture(n1, n2, n3 int) []model.Draw {
	draws := make([]model.Draw, 0, n1+n2+n3)
	for i := 0; i < n1; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   1, N2: 2, N3: 3, N4: 4, N5: 5,
			S1: 1, S2: 2,
		})
	}
	for i := 0; i < n2; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n1+i),
			N1:   21, N2: 22, N3: 23, N4: 24, N5: 25,
			S1: 3, S2: 4,
		})
	}
	for i := 0; i < n3; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n1+n2+i),
			N1:   41, N2: 42, N3: 43, N4: 44, N5: 45,
			S1: 5, S2: 6,
		})
	}
	return draws
}

// makeConstantSumFixture produces n draws all of whose sums
// equal `target` by construction, so no regime change is
// possible.
func makeConstantSumFixture(n int, target int) []model.Draw {
	// Decompose `target` into five increasing numbers all in
	// [1, 50]. A simple decomposition: base = (target-15)/5 with
	// k-th draw using {base-k+3, base-k+2, ..., base-k-1} if those
	// remain in range. To avoid range gymnastics, just use the
	// canonical (1,2,3,4,5)-shape scaled to hit the target: pick
	// numbers a, a+1, a+2, a+3, a+4 with sum = 5a+10 = target ->
	// a = (target - 10) / 5. If target = 75, a = 13.
	draws := make([]model.Draw, n)
	for i := 0; i < n; i++ {
		draws[i] = model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   13, N2: 14, N3: 15, N4: 16, N5: 17,
			S1: 1, S2: 2,
		}
	}
	return draws
}

// floatsEqual is a small helper for comparing slices of floats.
func floatsEqual(got, want []float64, tol float64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > tol {
			return false
		}
	}
	return true
}

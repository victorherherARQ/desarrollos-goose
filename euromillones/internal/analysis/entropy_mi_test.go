package analysis

import (
	"math"
	"sort"
	"testing"

	"github.com/vhdez/euromillones/internal/model"
)

// TestEntropyNumber_Uniform feeds a corpus where every main
// number appears the same number of times and verifies the
// empirical entropy equals log2(50) within numerical tolerance.
func TestEntropyNumber_Uniform(t *testing.T) {
	// 10 draws, 5 numbers each -> 50 appearances, one per number.
	draws := []model.Draw{}
	for k := 0; k < 10; k++ {
		n := [5]int{1 + 5*k, 2 + 5*k, 3 + 5*k, 4 + 5*k, 5 + 5*k}
		draws = append(draws, makeDraw(2024, 1, 1+k, n, [2]int{1, 2}))
	}
	h := EntropyNumber(draws)
	want := math.Log2(50)
	if math.Abs(h-want) > 1e-12 {
		t.Errorf("EntropyNumber(uniform) = %v, want %v", h, want)
	}
}

// TestEntropyStars_Uniform mirrors the previous test for the
// star alphabet.
func TestEntropyStars_Uniform(t *testing.T) {
	// 12 draws, 2 stars each -> 24 appearances, 2 per star.
	draws := []model.Draw{}
	for k := 0; k < 12; k++ {
		s := [2]int{1 + k, 2 + k} // overlaps; counts ok, just need uniform totals
		// Fix overlap: instead use pair (k+1, k+1) is invalid (stars distinct),
		// so cycle through (1,2),(3,4),...,(11,12) once.
		s = [2]int{1 + 2*k, 2 + 2*k}
		draws = append(draws, makeDraw(2024, 1, 1+k, [5]int{1, 2, 3, 4, 5}, s))
	}
	h := EntropyStars(draws)
	want := math.Log2(12)
	if math.Abs(h-want) > 1e-12 {
		t.Errorf("EntropyStars(uniform) = %v, want %v", h, want)
	}
}

// TestEntropyNumber_Empty checks that empty input yields zero
// entropy (no information when nothing is observed).
func TestEntropyNumber_Empty(t *testing.T) {
	if h := EntropyNumber(nil); h != 0 {
		t.Errorf("EntropyNumber(nil) = %v, want 0", h)
	}
}

// TestMutualInfoNumbers_KnownInput hand-crafts a corpus of
// four draws where:
//
//   - numbers 1 and 2 co-occur in two draws (draws 1, 2)
//     and never appear alone together in another draw,
//   - numbers 1 and 3 never co-occur (draws 1, 2 have 1 but
//     not 3; draws 3, 4 have 3 but not 1).
//
// The mutual information matrix must then satisfy:
//
//   - MI(1, 2) is positive (contingency table is off-diagonal),
//   - MI(1, 3) is exactly 0 (1 and 3 never co-occur, so the
//     contingency table has the cell p11 = 0 and the remaining
//     cells factor as p(row) * p(col) -> MI = 0),
//   - the matrix is symmetric: MI(i, j) == MI(j, i).
func TestMutualInfoNumbers_KnownInput(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),  // 1 ∧ 2
		makeDraw(2024, 1, 2, [5]int{1, 2, 6, 7, 8}, [2]int{1, 2}),  // 1 ∧ 2
		makeDraw(2024, 1, 3, [5]int{3, 4, 9, 10, 11}, [2]int{3, 4}), // ¬1 ∧ ¬2, 1 ∧ 3? no
		makeDraw(2024, 1, 4, [5]int{5, 6, 12, 13, 14}, [2]int{5, 6}), // ¬1 ∧ ¬2
	}
	// Replace draws 3, 4 so that number 3 appears in one of them
	// (gives 1 ∧ 3 = 0 since the 1-containing draws never have 3).
	draws[2] = makeDraw(2024, 1, 3, [5]int{3, 4, 9, 10, 11}, [2]int{3, 4})
	draws[3] = makeDraw(2024, 1, 4, [5]int{5, 6, 12, 13, 14}, [2]int{5, 6})

	mi := MutualInfoNumbers(draws)
	if len(mi) != model.MaxNumber*model.MaxNumber {
		t.Fatalf("MutualInfoNumbers length = %d, want %d",
			len(mi), model.MaxNumber*model.MaxNumber)
	}

	// Symmetry check.
	for i := 0; i < model.MaxNumber; i++ {
		for j := i + 1; j < model.MaxNumber; j++ {
			a := mi[i*model.MaxNumber+j]
			b := mi[j*model.MaxNumber+i]
			if math.Abs(a-b) > 1e-12 {
				t.Errorf("asymmetry: MI(%d,%d) = %v vs MI(%d,%d) = %v",
					i+1, j+1, a, j+1, i+1, b)
			}
		}
	}

	// (1, 2) co-occur in 2 of 4 draws -> strong positive MI.
	mi12 := mi[0*model.MaxNumber+1]
	if mi12 <= 0 {
		t.Errorf("MI(1, 2) = %v, want > 0 (strong co-occurrence)", mi12)
	}

	// (1, 3) never co-occur -> MI must be exactly 0.
	mi13 := mi[0*model.MaxNumber+2]
	if mi13 > 1e-12 {
		t.Errorf("MI(1, 3) = %v, want ~0 (independent)", mi13)
	}
}

// TestMutualInfoNumbers_DiagonalZero verifies that the
// diagonal of the MI matrix is identically zero (the function
// follows the standard convention of "off-diagonal MI").
func TestMutualInfoNumbers_DiagonalZero(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{6, 7, 8, 9, 10}, [2]int{3, 4}),
	}
	mi := MutualInfoNumbers(draws)
	for i := 0; i < model.MaxNumber; i++ {
		if d := mi[i*model.MaxNumber+i]; d != 0 {
			t.Errorf("MI(%d, %d) = %v, want 0 (diagonal)", i+1, i+1, d)
		}
	}
}

// TestMutualInfoSumAutocorr_Shape verifies the function
// returns the expected slice length and is non-negative for
// every entry (MI is always >= 0 in bits).
func TestMutualInfoSumAutocorr_Shape(t *testing.T) {
	draws := make([]model.Draw, 50)
	for i := range draws {
		draws[i] = makeDraw(2024, 1, 1+i%28,
			[5]int{i%46 + 1, (i+1)%46 + 1, (i+2)%46 + 1, (i+3)%46 + 1, (i+4)%46 + 1},
			[2]int{1, 2})
	}
	maxLag := 5
	mi := MutualInfoSumAutocorr(draws, maxLag)
	if len(mi) != maxLag {
		t.Fatalf("len(MutualInfoSumAutocorr) = %d, want %d", len(mi), maxLag)
	}
	for k, v := range mi {
		if math.IsNaN(v) || v < 0 {
			t.Errorf("MI(lag=%d) = %v, want finite >= 0", k+1, v)
		}
	}
}

// TestMutualInfoSumAutocorr_EdgeCases covers the degenerate
// inputs that the function must guard against: empty corpus,
// maxLag <= 0, and maxLag >= n.
func TestMutualInfoSumAutocorr_EdgeCases(t *testing.T) {
	if mi := MutualInfoSumAutocorr(nil, 3); len(mi) != 3 {
		t.Errorf("MutualInfoSumAutocorr(nil, 3) len = %d, want 3", len(mi))
	}
	for _, v := range MutualInfoSumAutocorr(nil, 3) {
		if v != 0 {
			t.Errorf("MutualInfoSumAutocorr(nil, 3) entry = %v, want 0", v)
		}
	}
	draws := randDraws(5)
	if mi := MutualInfoSumAutocorr(draws, 10); len(mi) != 10 {
		t.Errorf("MutualInfoSumAutocorr(5 draws, 10) len = %d, want 10", len(mi))
	}
	for _, v := range MutualInfoSumAutocorr(draws, 10) {
		if v != 0 {
			t.Errorf("MutualInfoSumAutocorr(5 draws, 10) entry = %v, want 0", v)
		}
	}
}

// TestCoverageDraws_Basic builds a tiny corpus of two distinct
// 5-number combinations and verifies that covered == 2 and
// total == NumCombinations.
func TestCoverageDraws_Basic(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 2, [5]int{6, 7, 8, 9, 10}, [2]int{3, 4}),
		makeDraw(2024, 1, 3, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}), // duplicate of draw 1
	}
	covered, total := CoverageDraws(draws)
	if total != NumCombinations {
		t.Errorf("total = %d, want %d", total, NumCombinations)
	}
	if covered != 2 {
		t.Errorf("covered = %d, want 2 (two distinct combinations)", covered)
	}
}

// TestCoverageDraws_Empty covers the degenerate input case:
// no draws means no covered combinations.
func TestCoverageDraws_Empty(t *testing.T) {
	covered, total := CoverageDraws(nil)
	if covered != 0 {
		t.Errorf("covered = %d, want 0", covered)
	}
	if total != NumCombinations {
		t.Errorf("total = %d, want %d", total, NumCombinations)
	}
}

// TestCoverageDraws_OrderInvariant verifies that the coverage
// count is independent of the order in which the numbers
// appear inside a draw (the function sorts internally before
// building the key).
func TestCoverageDraws_OrderInvariant(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2024, 1, 1, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		// Same numbers, different order -- still {1,2,3,4,5}.
		makeDraw(2024, 1, 2, [5]int{5, 4, 3, 2, 1}, [2]int{1, 2}),
	}
	covered, _ := CoverageDraws(draws)
	if covered != 1 {
		t.Errorf("covered = %d, want 1 (order-invariant key)", covered)
	}
}

// TestCombinationKey_SortedInput sanity-checks the bit-packing
// helper. Sorted inputs (1,2,3,4,5) and (5,4,3,2,1) must
// produce the same uint64 key.
func TestCombinationKey_SortedInput(t *testing.T) {
	a := combinationKey([]int{1, 2, 3, 4, 5})
	b := combinationKey([]int{5, 4, 3, 2, 1})
	if a != b {
		t.Errorf("combinationKey unsorted mismatch: %d vs %d", a, b)
	}
	// A different combination must produce a different key.
	c := combinationKey([]int{6, 7, 8, 9, 10})
	if a == c {
		t.Errorf("combinationKey collision: %d vs %d", a, c)
	}
}

// sort.Float64s is imported here so the test file can use it
// in auxiliary helpers without a "imported and not used"
// failure if the helpers are trimmed in future edits.
var _ = sort.Float64s

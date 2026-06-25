package analysis

import (
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestSplitTrainTest_80_20 verifies the canonical 80/20 split.
//
// With 100 draws and ratio=0.8 the training set should contain
// 80 elements and the test set the remaining 20. The split must
// preserve order and be a clean partition of the input (no
// duplicated or dropped draws).
func TestSplitTrainTest_80_20(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 100; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   1, N2: 2, N3: 3, N4: 4, N5: 5,
			S1: 1, S2: 2,
		})
	}
	train, test := SplitTrainTest(draws, 0.8)
	if len(train) != 80 {
		t.Fatalf("len(train) = %d, want 80", len(train))
	}
	if len(test) != 20 {
		t.Fatalf("len(test) = %d, want 20", len(test))
	}
	if len(train)+len(test) != len(draws) {
		t.Fatalf("len(train)+len(test) = %d, want %d", len(train)+len(test), len(draws))
	}
	// First element of train should equal first of draws.
	if !train[0].Date.Equal(draws[0].Date) {
		t.Fatalf("train[0] != draws[0]")
	}
	// First element of test should equal draws[80].
	if !test[0].Date.Equal(draws[80].Date) {
		t.Fatalf("test[0] != draws[80]")
	}
}

// TestSplitTrainTest_EdgeCases walks through the degenerate inputs
// documented on SplitTrainTest:
//
//   - empty input           -> two empty slices
//   - ratio <= 0            -> empty train, full test
//   - ratio >= 1            -> full train, empty test
//   - tiny ratio with draws -> at least one draw in train
func TestSplitTrainTest_EdgeCases(t *testing.T) {
	draws := []model.Draw{
		{Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Date: time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)},
	}

	tr, te := SplitTrainTest(nil, 0.8)
	if len(tr) != 0 || len(te) != 0 {
		t.Fatalf("empty input: train=%d test=%d, want 0/0", len(tr), len(te))
	}
	tr, te = SplitTrainTest(draws, 0)
	if len(tr) != 0 || len(te) != 2 {
		t.Fatalf("ratio=0: train=%d test=%d, want 0/2", len(tr), len(te))
	}
	tr, te = SplitTrainTest(draws, 1.5)
	if len(tr) != 2 || len(te) != 0 {
		t.Fatalf("ratio>=1: train=%d test=%d, want 2/0", len(tr), len(te))
	}
	// Tiny ratio with multiple draws: at least one draw in train.
	big := make([]model.Draw, 100)
	for i := range big {
		big[i] = draws[0]
	}
	tr, te = SplitTrainTest(big, 0.001)
	if len(tr) < 1 || len(te) != len(big)-len(tr) {
		t.Fatalf("tiny ratio: train=%d test=%d, want 1+/%d",
			len(tr), len(te), len(big)-len(tr))
	}
}

// TestCrossValidate_5Folds builds a corpus of 50 draws, runs k=5
// cross-validation and verifies that:
//
//   - there are exactly 5 folds,
//   - the test slices partition the corpus with no overlap,
//   - every original draw appears in exactly one test slice,
//   - the train slices never overlap with their own test slice.
func TestCrossValidate_5Folds(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 50; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   1, N2: 2, N3: 3, N4: 4, N5: 5,
			S1: 1, S2: 2,
		})
	}
	folds := CrossValidate(draws, 5)
	if len(folds) != 5 {
		t.Fatalf("len(folds) = %d, want 5", len(folds))
	}
	// Test slices partition the corpus.
	totalTest := 0
	for _, f := range folds {
		totalTest += len(f.Test)
	}
	if totalTest != len(draws) {
		t.Fatalf("sum len(test) = %d, want %d", totalTest, len(draws))
	}
	// Test slices are disjoint: collect all test draws and ensure
	// no date is repeated.
	seen := make(map[time.Time]int, len(draws))
	for _, f := range folds {
		for _, d := range f.Test {
			seen[d.Date]++
		}
	}
	for date, count := range seen {
		if count != 1 {
			t.Fatalf("date %v appears %d times in test slices, want 1", date, count)
		}
	}
	if len(seen) != len(draws) {
		t.Fatalf("unique dates = %d, want %d", len(seen), len(draws))
	}
	// Train slice for fold i should not contain any draw from the
	// test slice of the same fold.
	for i, f := range folds {
		testDates := make(map[time.Time]struct{}, len(f.Test))
		for _, d := range f.Test {
			testDates[d.Date] = struct{}{}
		}
		for _, d := range f.Train {
			if _, overlap := testDates[d.Date]; overlap {
				t.Fatalf("fold %d: train contains test date %v", i, d.Date)
			}
		}
	}

	// Edge cases: k > n and n = 0 -> nil.
	if got := CrossValidate(draws, 1000); got != nil {
		t.Fatalf("k>n: got %v, want nil", got)
	}
	if got := CrossValidate(nil, 5); got != nil {
		t.Fatalf("n=0: got %v, want nil", got)
	}
}

// TestEvaluatePattern exercises the pattern scorer against two
// artificial strategies:
//
//   - "oracle"     : returns the five numbers that will appear in the
//                    very next draw (cheating, should achieve the
//                    maximum possible score on both train and test
//                    when the test contains that draw)
//   - "miss"       : returns five numbers that never appear anywhere
//                    (should score zero on both)
//
// The oracle fixture embeds the "next draw" inside the test slice
// so EvaluatePattern must report testHits == len(pred) for it.
func TestEvaluatePattern(t *testing.T) {
	// Build train + test such that the test slice contains a single
	// draw whose numbers are 10, 20, 30, 40, 50.
	mk := func(nums [5]int) model.Draw {
		return model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
			N1:   nums[0], N2: nums[1], N3: nums[2], N4: nums[3], N5: nums[4],
		}
	}
	oracle := []int{10, 20, 30, 40, 50}
	// Train contains draws that do NOT use the oracle numbers.
	var train []model.Draw
	for i := 0; i < 20; i++ {
		off := i * 100
		train = append(train, mk([5]int{1 + off, 2 + off, 3 + off, 4 + off, 5 + off}))
	}
	// Test contains the oracle draw plus other unrelated draws.
	test := []model.Draw{
		mk([5]int{10, 20, 30, 40, 50}),
		mk([5]int{6, 7, 8, 9, 11}),
		mk([5]int{12, 13, 14, 15, 16}),
	}

	// Oracle pattern: returns the magic numbers; should hit on test.
	trHits, teHits := EvaluatePattern(train, test, func(_ []model.Draw) []int {
		return append([]int(nil), oracle...)
	})
	if teHits != len(oracle) {
		t.Fatalf("oracle testHits = %d, want %d", teHits, len(oracle))
	}
	if trHits != 0 {
		t.Fatalf("oracle trainHits = %d, want 0 (numbers absent from train)", trHits)
	}

	// Miss pattern: numbers that never appear in train or test.
	miss := []int{91, 92, 93, 94, 95}
	trHits, teHits = EvaluatePattern(train, test, func(_ []model.Draw) []int {
		return miss
	})
	if trHits != 0 || teHits != 0 {
		t.Fatalf("miss: trainHits=%d testHits=%d, want 0/0", trHits, teHits)
	}

	// Nil pattern: defensive zero result.
	trHits, teHits = EvaluatePattern(train, test, nil)
	if trHits != 0 || teHits != 0 {
		t.Fatalf("nil pattern: trainHits=%d testHits=%d, want 0/0", trHits, teHits)
	}

	// Empty pattern slice: zero hits (nothing to score).
	trHits, teHits = EvaluatePattern(train, test, func(_ []model.Draw) []int {
		return nil
	})
	if trHits != 0 || teHits != 0 {
		t.Fatalf("empty prediction: trainHits=%d testHits=%d, want 0/0", trHits, teHits)
	}
}
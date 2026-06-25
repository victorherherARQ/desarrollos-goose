// Backtesting helpers for the Euromillones analyzer.
//
// The functions in this file split a chronological draw corpus into
// training and held-out subsets so that a strategy (any function
// that consumes a corpus and returns a prediction) can be scored
// against data it has never seen.
//
// Convention: draws are assumed to be ordered ascending by Date
// (oldest first, most recent last), matching the rest of the
// analysis package. SplitTrainTest slices by index, never by date,
// so the temporal order is preserved.
package analysis

import (
	"math"

	"github.com/vhdez/euromillones/internal/model"
)

// Fold is a single (train, test) pair produced by CrossValidate.
type Fold struct {
	Index int
	Train []model.Draw
	Test  []model.Draw
}

// SplitTrainTest divides draws into a training and a test slice
// using a chronological 80/20-style split (or any other ratio in
// (0, 1)). The split point is computed as round(len(draws) * ratio);
// the first `split` elements go to train and the remainder to test.
//
// Edge cases:
//   - empty input        -> two empty slices
//   - ratio <= 0         -> empty train, full test
//   - ratio >= 1         -> full train, empty test
//   - ratio * n rounds to 0 with at least one draw -> train gets the
//     first draw so callers always see a non-trivial training set
func SplitTrainTest(draws []model.Draw, trainRatio float64) (train, test []model.Draw) {
	n := len(draws)
	if n == 0 {
		return []model.Draw{}, []model.Draw{}
	}
	if trainRatio <= 0 {
		return []model.Draw{}, append([]model.Draw(nil), draws...)
	}
	if trainRatio >= 1 {
		return append([]model.Draw(nil), draws...), []model.Draw{}
	}
	split := int(math.Round(float64(n) * trainRatio))
	if split < 1 {
		split = 1
	}
	if split > n-1 {
		split = n - 1
	}
	// Defensive copies so callers can mutate either slice freely.
	train = append([]model.Draw(nil), draws[:split]...)
	test = append([]model.Draw(nil), draws[split:]...)
	return train, test
}

// CrossValidate produces k Folds by partitioning the corpus into k
// contiguous, non-overlapping chunks and using each chunk in turn
// as the test set while the remaining chunks form the training set.
//
// Special cases:
//   - k <= 0 or k > n  -> nil (no meaningful split possible)
//   - n == 0           -> nil
//   - otherwise        -> exactly k Folds covering the full corpus
//     with no overlap between the test slices; train slices may
//     overlap across folds but never with the test slice of the
//     same fold.
func CrossValidate(draws []model.Draw, k int) []Fold {
	n := len(draws)
	if k <= 0 || n == 0 || k > n {
		return nil
	}
	folds := make([]Fold, k)
	base := n / k
	extra := n % k
	idx := 0
	for i := 0; i < k; i++ {
		// Distribute the remainder across the first `extra` folds
		// by giving them one extra element each. This keeps the
		// test slices as equal in size as possible.
		size := base
		if i < extra {
			size++
		}
		test := append([]model.Draw(nil), draws[idx:idx+size]...)
		// Train = everything except the test slice for this fold.
		// Build it by concatenating the prefix and suffix.
		prefix := append([]model.Draw(nil), draws[:idx]...)
		suffix := append([]model.Draw(nil), draws[idx+size:]...)
		train := append(prefix, suffix...)
		folds[i] = Fold{Index: i, Train: train, Test: test}
		idx += size
	}
	return folds
}

// EvaluatePattern scores a pattern function against a corpus and
// returns:
//
//	trainHits = how many numbers the pattern predicted that appear
//	            in at least one train draw (upper-bound measure of
//	            in-sample fit)
//	testHits  = same definition but against the held-out test slice
//
// Both counts are normalised by the number of test/train draws so
// callers can compare across folds of different sizes:
//
//	hits_per_draw = hits / len(corpus)
//
// The pattern function must return the predicted numbers (size
// model.NumNumbers) for the next draw; the convention here is that
// the prediction "hits" if every predicted number appears somewhere
// in the corpus. This is intentionally permissive: we are checking
// pattern coverage, not exact-match accuracy (Euromillones draws
// are sampled with replacement, so single-draw exact matches are
// essentially impossible).
func EvaluatePattern(train, test []model.Draw, pattern func([]model.Draw) []int) (trainHits, testHits int) {
	if pattern == nil {
		return 0, 0
	}
	pred := pattern(train)
	if len(pred) == 0 {
		return 0, 0
	}
	predSet := make(map[int]struct{}, len(pred))
	for _, n := range pred {
		predSet[n] = struct{}{}
	}
	countHits := func(corpus []model.Draw) int {
		if len(corpus) == 0 {
			return 0
		}
		seen := make(map[int]struct{}, len(predSet))
		for _, d := range corpus {
			for _, n := range d.Numbers() {
				if _, ok := predSet[n]; ok {
					seen[n] = struct{}{}
				}
			}
		}
		// Hits = number of distinct predicted numbers observed at
		// least once in the corpus.
		return len(seen)
	}
	return countHits(train), countHits(test)
}
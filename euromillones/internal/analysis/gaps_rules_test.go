package analysis

import (
	"math"
	"math/rand"
	"sort"
	"testing"

	"github.com/vhdez/euromillones/internal/model"
)

// deterministicRNG returns a *rand.Rand seeded with the given
// value so the tests are reproducible.
func deterministicRNG(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}

// TestUniformRule_Deterministic verifies that seeding the RNG
// produces identical draws across runs.
func TestUniformRule_Deterministic(t *testing.T) {
	r1 := UniformRule{}.Generate(deterministicRNG(42))
	r2 := UniformRule{}.Generate(deterministicRNG(42))
	if !equalIntSlice(r1, r2) {
		t.Errorf("UniformRule not deterministic: %v vs %v", r1, r2)
	}
}

// TestUniformRule_Validity checks that 1000 draws each contain
// 5 distinct sorted numbers in [1, 50].
func TestUniformRule_Validity(t *testing.T) {
	rng := deterministicRNG(1)
	for i := 0; i < 1000; i++ {
		d := UniformRule{}.Generate(rng)
		if len(d) != model.NumNumbers {
			t.Fatalf("draw %d has %d numbers, want %d", i, len(d), model.NumNumbers)
		}
		if !sort.IntsAreSorted(d) {
			t.Fatalf("draw %d not sorted: %v", i, d)
		}
		seen := make(map[int]struct{}, len(d))
		for _, v := range d {
			if v < model.MinNumber || v > model.MaxNumber {
				t.Fatalf("draw %d has value %d out of range", i, v)
			}
			if _, ok := seen[v]; ok {
				t.Fatalf("draw %d has duplicate %d", i, v)
			}
			seen[v] = struct{}{}
		}
	}
}

// TestClusterRule_Validity checks that ClusterRule produces
// valid draws (5 sorted distinct numbers).
func TestClusterRule_Validity(t *testing.T) {
	rng := deterministicRNG(2)
	for i := 0; i < 500; i++ {
		d := ClusterRule{}.Generate(rng)
		if len(d) != model.NumNumbers {
			t.Fatalf("draw %d has %d numbers, want %d", i, len(d), model.NumNumbers)
		}
		if !sort.IntsAreSorted(d) {
			t.Fatalf("draw %d not sorted: %v", i, d)
		}
	}
}

// TestSpacedRule_RespectsMinGap verifies that every draw
// produced by SpacedRule has all gaps >= the configured
// MinGap.
func TestSpacedRule_RespectsMinGap(t *testing.T) {
	rng := deterministicRNG(3)
	rule := SpacedRule{MinGap: 5}
	for i := 0; i < 200; i++ {
		d := rule.Generate(rng)
		if len(d) != model.NumNumbers {
			t.Fatalf("draw %d has %d numbers, want %d", i, len(d), model.NumNumbers)
		}
		for j := 1; j < len(d); j++ {
			if d[j]-d[j-1] < rule.MinGap {
				t.Fatalf("draw %d: gap %d->%d = %d, want >= %d (draw=%v)",
					i, d[j-1], d[j], d[j]-d[j-1], rule.MinGap, d)
			}
		}
	}
}

// TestEmpiricalGapsRule_FallsBackToUniform verifies that the
// empirical rule with an empty training corpus returns the
// uniform rule's output (length, sort, range checks).
func TestEmpiricalGapsRule_FallsBackToUniform(t *testing.T) {
	rule := EmpiricalGapsRule{Train: nil, MaxStart: 5}
	rng := deterministicRNG(4)
	d := rule.Generate(rng)
	if len(d) != model.NumNumbers {
		t.Fatalf("empirical fallback has %d numbers, want %d", len(d), model.NumNumbers)
	}
	if !sort.IntsAreSorted(d) {
		t.Fatalf("empirical fallback not sorted: %v", d)
	}
	for _, v := range d {
		if v < model.MinNumber || v > model.MaxNumber {
			t.Fatalf("empirical fallback value %d out of range", v)
		}
	}
}

// TestGenerateWithRule_Count verifies that the helper returns
// exactly n draws.
func TestGenerateWithRule_Count(t *testing.T) {
	rng := deterministicRNG(5)
	draws := GenerateWithRule(UniformRule{}, 17, rng)
	if len(draws) != 17 {
		t.Fatalf("GenerateWithRule returned %d draws, want 17", len(draws))
	}
}

// TestScoreRule_OnIdentical verifies that scoring the uniform
// rule against an empty target returns (0, 0).
func TestScoreRule_OnEmpty(t *testing.T) {
	rng := deterministicRNG(6)
	mean, top := ScoreRule(UniformRule{}, nil, rng, 10)
	if mean != 0 || top != 0 {
		t.Errorf("ScoreRule(nil target) = (%v, %v), want (0, 0)", mean, top)
	}
}

// TestScoreRule_RangeChecks verifies that scores fall in
// the valid [0, 5] range and that they are finite.
func TestScoreRule_RangeChecks(t *testing.T) {
	rng := deterministicRNG(7)
	target := make([]model.Draw, 50)
	for i := range target {
		target[i] = makeDraw(2024, 1, 1+i%28,
			[5]int{1 + i%5, 6 + i%5, 11 + i%5, 21 + i%5, 31 + i%5},
			[2]int{1, 2})
	}
	rules := []Rule{UniformRule{}, ClusterRule{}, SpacedRule{MinGap: 5}}
	for _, r := range rules {
		mean, top := ScoreRule(r, target, rng, 50)
		if math.IsNaN(mean) || math.IsNaN(top) {
			t.Errorf("rule %T: NaN scores (%v, %v)", r, mean, top)
		}
		if mean < 0 || mean > float64(model.NumNumbers) {
			t.Errorf("rule %T: mean = %v, want in [0, %d]", r, mean, model.NumNumbers)
		}
		if top < 0 || top > float64(model.NumNumbers) {
			t.Errorf("rule %T: top = %v, want in [0, %d]", r, top, model.NumNumbers)
		}
	}
}

// TestBaselineMatches verifies the closed-form baseline:
//   E[matches] = NumNumbers * (NumNumbers / MaxNumber)
//             = 5 * (5 / 50) = 0.5
func TestBaselineMatches(t *testing.T) {
	want := 0.5
	if got := BaselineMatches(); math.Abs(got-want) > 1e-12 {
		t.Errorf("BaselineMatches = %v, want %v", got, want)
	}
}

// TestMatchCount_Known verifies the helper directly with a
// hand-picked example.
func TestMatchCount_Known(t *testing.T) {
	a := []int{1, 2, 3, 4, 5}
	b := []int{1, 3, 7, 9, 11}
	// matches: 1, 3 -> 2
	if got := matchCount(a, b); got != 2 {
		t.Errorf("matchCount([1..5], [1,3,7,9,11]) = %d, want 2", got)
	}
	// Identical slices -> 5.
	if got := matchCount(a, []int{1, 2, 3, 4, 5}); got != 5 {
		t.Errorf("matchCount(self) = %d, want 5", got)
	}
	// Empty intersection.
	if got := matchCount([]int{1, 2, 3, 4, 5}, []int{6, 7, 8, 9, 10}); got != 0 {
		t.Errorf("matchCount(disjoint) = %d, want 0", got)
	}
}

// equalIntSlice returns true iff a and b contain the same
// values in the same order.
func equalIntSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

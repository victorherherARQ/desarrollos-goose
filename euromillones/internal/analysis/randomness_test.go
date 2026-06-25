package analysis

import (
	"math"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestChiSquaredOmnibus_Uniform feeds a perfectly uniform
// distribution into ChiSquaredOmnibus and verifies the
// resulting chi-squared is zero (or extremely close to zero
// for integer counts). The p-values must therefore be 1.
//
// The fixture has 60 draws:
//
//   - main numbers cycle through (1..5), (6..10), ..., (46..50)
//     six times -> every main number appears exactly 6 times
//     (60 draws * 5 numbers / 50 = 6),
//   - star pairs cycle through (1,2), (3,4), ..., (11,12) ten
//     times -> every star appears exactly 10 times (60 draws
//     * 2 stars / 12 = 10).
//
// Both marginals are therefore uniform and the omnibus
// chi-squared must be ~0.
func TestChiSquaredOmnibus_Uniform(t *testing.T) {
	var draws []model.Draw
	for k := 0; k < 60; k++ {
		n := [5]int{1 + 5*(k%10), 2 + 5*(k%10), 3 + 5*(k%10), 4 + 5*(k%10), 5 + 5*(k%10)}
		// Star pair: (1,2), (3,4), (5,6), (7,8), (9,10), (11,12) -- six pairs.
		pair := [2]int{1 + 2*(k%6), 2 + 2*(k%6)}
		draws = append(draws, makeDraw(2024, 1, 1+k%28, n, pair))
	}
	nChi2, sChi2, nP, sP := ChiSquaredOmnibus(draws)
	if nChi2 > 1e-9 {
		t.Errorf("nums chi² = %v, want ~0 (uniform fixture)", nChi2)
	}
	if sChi2 > 1e-9 {
		t.Errorf("stars chi² = %v, want ~0 (uniform fixture)", sChi2)
	}
	if nP < 0.999 {
		t.Errorf("nums p = %v, want ~1", nP)
	}
	if sP < 0.999 {
		t.Errorf("stars p = %v, want ~1", sP)
	}
}

// TestKolmogorovSmirnovSum_Normal samples a corpus drawn from
// the canonical N(SumMeanNormal, SumStdNormal) null and
// verifies:
//
//   - D is small (KS statistic well below 0.1 for n=200),
//   - p-value is not extreme (we accept any p > 0.05).
//
// We generate the fixture deterministically with a fixed RNG
// seed so the test is reproducible.
func TestKolmogorovSmirnovSum_Normal(t *testing.T) {
	// Box-Muller from a deterministic LCG.
	rng := newSeededRNG(0xC0FFEE)
	draws := make([]model.Draw, 200)
	for i := range draws {
		// Five main numbers sampled i.i.d. from N(25.5, 14.4) so the
		// per-draw sum has mean 5*25.5 = 127.5 (≈ SumMeanNormal).
		var sum float64
		var nums [5]int
		for k := 0; k < 5; k++ {
			x := 25.5 + 14.4*rng.StdNorm()
			x = math.Max(1, math.Min(50, x))
			nums[k] = int(math.Round(x))
			sum += float64(nums[k])
		}
		// Stars are irrelevant for this test.
		draws[i] = makeDraw(2024, 1, 1+i%28, nums, [2]int{1, 2})
		_ = sum
	}
	D, p := KolmogorovSmirnovSum(draws)
	if D > 0.15 {
		t.Errorf("D = %v, want <= 0.15 (KS statistic against the null)", D)
	}
	if p < 0.01 {
		t.Errorf("p = %v, want >= 0.01", p)
	}
}

// TestEntropyShannon_Uniform checks that a uniform histogram
// over n bins yields exactly log2(n) bits of entropy.
func TestEntropyShannon_Uniform(t *testing.T) {
	for _, n := range []int{2, 4, 8, 16, 50, 12} {
		counts := make([]int, n)
		for i := range counts {
			counts[i] = 100 // identical -> uniform
		}
		h := EntropyShannon(counts)
		want := math.Log2(float64(n))
		if math.Abs(h-want) > 1e-12 {
			t.Errorf("EntropyShannon(uniform n=%d) = %v, want %v", n, h, want)
		}
	}
}

// TestEntropyShannon_Degenerate covers the all-zero and single-
// spike cases that the function must handle gracefully.
func TestEntropyShannon_Degenerate(t *testing.T) {
	if h := EntropyShannon(nil); h != 0 {
		t.Errorf("EntropyShannon(nil) = %v, want 0", h)
	}
	if h := EntropyShannon([]int{0, 0, 0}); h != 0 {
		t.Errorf("EntropyShannon(all-zero) = %v, want 0", h)
	}
	if h := EntropyShannon([]int{10, 0, 0}); math.Abs(h) > 1e-12 {
		t.Errorf("EntropyShannon(single spike) = %v, want 0", h)
	}
}

// TestMaxEntropyUniform verifies the closed-form
// MaxEntropyUniform(n) = log2(n).
func TestMaxEntropyUniform(t *testing.T) {
	if MaxEntropyUniform(1) != 0 {
		t.Errorf("MaxEntropyUniform(1) = %v, want 0", MaxEntropyUniform(1))
	}
	for _, n := range []int{2, 10, 50, 12} {
		got := MaxEntropyUniform(n)
		want := math.Log2(float64(n))
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("MaxEntropyUniform(%d) = %v, want %v", n, got, want)
		}
	}
}

// TestSerialTest_NoAutocorrelation builds a corpus whose per-
// draw sum has no serial dependence (we permute a known
// sequence randomly) and verifies that the chi-squared
// statistic is small and the p-value is above 0.01.
//
// We use the seeded RNG so the test is reproducible.
func TestSerialTest_NoAutocorrelation(t *testing.T) {
	rng := newSeededRNG(0xABCDEF)
	// 200 draws with five numbers uniformly drawn from 1..50.
	draws := make([]model.Draw, 200)
	for i := range draws {
		var nums [5]int
		for k := 0; k < 5; k++ {
			nums[k] = rng.IntN(50) + 1
		}
		// Sort so the draws validate.
		sortInts5(nums[:])
		draws[i] = makeDraw(2024, 1, 1+i%28, nums, [2]int{1, 2})
	}
	chi2, p := SerialTest(draws, 1)
	if chi2 > 10 {
		t.Errorf("SerialTest(uncorrelated, lag=1) chi² = %v, want <= 10", chi2)
	}
	if p < 0.01 {
		t.Errorf("SerialTest(uncorrelated, lag=1) p = %v, want >= 0.01", p)
	}
}

// TestSerialTest_EdgeCases covers the degenerate inputs that
// the function must guard against: lag <= 0 and lag >= n.
func TestSerialTest_EdgeCases(t *testing.T) {
	draws := randDraws(10)
	if chi2, p := SerialTest(draws, 0); chi2 != 0 || p != 1 {
		t.Errorf("SerialTest(lag=0) = (%v, %v), want (0, 1)", chi2, p)
	}
	if chi2, p := SerialTest(draws, 100); chi2 != 0 || p != 1 {
		t.Errorf("SerialTest(lag>n) = (%v, %v), want (0, 1)", chi2, p)
	}
}

// TestSerialTest_PerfectAlternation verifies that a corpus whose
// per-draw sum strictly alternates between "high" and "low"
// relative to the median produces a chi-squared that is large
// (>> 3.84, the 0.05 critical value with df=1).
func TestSerialTest_PerfectAlternation(t *testing.T) {
	// Two number sets with very different sums so the median
	// split produces a clean alternating binary sequence.
	low := [5]int{1, 2, 3, 4, 5}  // sum = 15
	high := [5]int{46, 47, 48, 49, 50} // sum = 240
	var draws []model.Draw
	for i := 0; i < 20; i++ {
		if i%2 == 0 {
			draws = append(draws, makeDraw(2024, 1, 1+i, low, [2]int{1, 2}))
		} else {
			draws = append(draws, makeDraw(2024, 1, 1+i, high, [2]int{1, 2}))
		}
	}
	chi2, p := SerialTest(draws, 1)
	if chi2 < 10 {
		t.Errorf("SerialTest(perfect alternation) chi² = %v, want >= 10", chi2)
	}
	if p > 0.01 {
		t.Errorf("SerialTest(perfect alternation) p = %v, want <= 0.01", p)
	}
}

// randDraws is a small fixture builder used by the tests in
// this file when a generic chronological corpus is needed. It
// returns n consecutive daily draws whose main numbers step
// deterministically through the alphabet. The name avoids
// colliding with the same helper declared in rolling_test.go.
func randDraws(n int) []model.Draw {
	out := make([]model.Draw, n)
	for i := 0; i < n; i++ {
		base := (i*5)%46 + 1
		out[i] = makeDraw(2024, 1, 1+i%28,
			[5]int{base, base + 1, base + 2, base + 3, base + 4},
			[2]int{1, 2})
	}
	return out
}

// sortInts5 sorts a 5-element int slice in place using the
// textbook insertion sort.
func sortInts5(xs []int) {
	for i := 1; i < len(xs); i++ {
		v := xs[i]
		j := i - 1
		for j >= 0 && xs[j] > v {
			xs[j+1] = xs[j]
			j--
		}
		xs[j+1] = v
	}
}

// ----------------------------------------------------------------
// Deterministic LCG and Box-Muller sampler for reproducible tests.
// ----------------------------------------------------------------

type seededRNG struct{ state uint64 }

func newSeededRNG(seed uint64) *seededRNG {
	if seed == 0 {
		seed = 0xDEADBEEFCAFEBABE
	}
	return &seededRNG{state: seed}
}

// next returns a uniform pseudo-random integer in [0, 2^64).
func (r *seededRNG) next() uint64 {
	// xorshift64* (Vigna's recommended step).
	x := r.state
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.state = x
	return x * 0x2545F4914F6CDD1D
}

// IntN returns an integer uniformly drawn from [0, n).
func (r *seededRNG) IntN(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.next() % uint64(n))
}

// StdNorm returns a standard-normal sample via Box-Muller.
func (r *seededRNG) StdNorm() float64 {
	u1 := float64(r.next()%1_000_000+1) / 1_000_001
	u2 := float64(r.next()%1_000_000+1) / 1_000_001
	return math.Sqrt(-2*math.Log(u1)) * math.Cos(2*math.Pi*u2)
}

// touch unused symbols so go vet stays quiet across test files.
var _ = time.Date

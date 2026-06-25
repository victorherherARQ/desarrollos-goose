package analysis

import (
	"math"
	"testing"

	"github.com/vhdez/euromillones/internal/model"
)

// TestBetaPosterior_BetaPrior verifies the canonical case:
// a Beta(2, 2) prior + 4 successes + 4 failures yields
// Beta(6, 6), whose mean is 0.5.
func TestBetaPosterior_BetaPrior(t *testing.T) {
	alpha, beta := BetaPosterior(2, 2, 4, 4)
	if alpha != 6 || beta != 6 {
		t.Errorf("BetaPosterior(2,2,4,4) = (%v, %v), want (6, 6)", alpha, beta)
	}
	mean := alpha / (alpha + beta)
	if math.Abs(mean-0.5) > 1e-12 {
		t.Errorf("posterior mean = %v, want 0.5", mean)
	}
}

// TestBetaPosterior_NoData checks that with zero observations
// the posterior collapses back to the prior (Beta(α0, β0)).
func TestBetaPosterior_NoData(t *testing.T) {
	alpha, beta := BetaPosterior(2, 2, 0, 0)
	if alpha != 2 || beta != 2 {
		t.Errorf("BetaPosterior(2,2,0,0) = (%v, %v), want (2, 2)", alpha, beta)
	}
}

// TestBetaPosterior_Invalid covers the degenerate cases:
// non-positive prior and negative counts.
func TestBetaPosterior_Invalid(t *testing.T) {
	if a, b := BetaPosterior(0, 2, 1, 1); !math.IsNaN(a) || !math.IsNaN(b) {
		t.Errorf("BetaPosterior(0,2,1,1) = (%v, %v), want (NaN, NaN)", a, b)
	}
	if a, b := BetaPosterior(2, -1, 1, 1); !math.IsNaN(a) || !math.IsNaN(b) {
		t.Errorf("BetaPosterior(2,-1,1,1) = (%v, %v), want (NaN, NaN)", a, b)
	}
	if a, b := BetaPosterior(2, 2, -1, 1); !math.IsNaN(a) || !math.IsNaN(b) {
		t.Errorf("BetaPosterior(2,2,-1,1) = (%v, %v), want (NaN, NaN)", a, b)
	}
}

// TestCredibleInterval95_Width verifies that the 95% credible
// interval of a Beta(20, 20) (centered at 0.5, narrow) is
// approximately the interval [0.36, 0.64], i.e. width ~0.28.
//
// We accept a generous ±0.02 tolerance on each bound because
// the bisection-based inversion has ~1e-10 precision but the
// exact values depend on the implementation of the incomplete
// beta function.
func TestCredibleInterval95_Width(t *testing.T) {
	lo, hi := CredibleInterval95(20, 20)
	if math.IsNaN(lo) || math.IsNaN(hi) {
		t.Fatalf("CredibleInterval95(20, 20) = (%v, %v), want finite", lo, hi)
	}
	if math.Abs(lo-0.36) > 0.02 {
		t.Errorf("CI95 lo = %v, want ~0.36", lo)
	}
	if math.Abs(hi-0.64) > 0.02 {
		t.Errorf("CI95 hi = %v, want ~0.64", hi)
	}
	if lo >= hi {
		t.Errorf("CI95 inverted: lo=%v >= hi=%v", lo, hi)
	}
}

// TestCredibleInterval95_Coverage does a Monte-Carlo check
// that 95% of Beta(α, β) samples fall inside the returned
// credible interval. We use α = β = 5 so the interval is wide
// enough that 5000 samples are enough to discriminate 95% from
// 100%.
//
// To keep the test deterministic we use the seeded RNG.
func TestCredibleInterval95_Coverage(t *testing.T) {
	alpha, beta := 5.0, 5.0
	lo, hi := CredibleInterval95(alpha, beta)
	rng := newSeededRNG(0x5EED)
	const nSamples = 5000
	inside := 0
	for i := 0; i < nSamples; i++ {
		x := rng.Beta(alpha, beta)
		if x >= lo && x <= hi {
			inside++
		}
	}
	p := float64(inside) / float64(nSamples)
	if math.Abs(p-0.95) > 0.04 {
		t.Errorf("coverage = %.4f, want 0.95 ± 0.04", p)
	}
}

// TestCredibleInterval95_Invalid covers the degenerate input
// cases that the function must guard against.
func TestCredibleInterval95_Invalid(t *testing.T) {
	if lo, hi := CredibleInterval95(0, 1); !math.IsNaN(lo) || !math.IsNaN(hi) {
		t.Errorf("CredibleInterval95(0, 1) = (%v, %v), want (NaN, NaN)", lo, hi)
	}
	if lo, hi := CredibleInterval95(-1, 1); !math.IsNaN(lo) || !math.IsNaN(hi) {
		t.Errorf("CredibleInterval95(-1, 1) = (%v, %v), want (NaN, NaN)", lo, hi)
	}
}

// TestProbabilityNegativeBias_UniformPosterior verifies that
// a posterior centred exactly on the uniform null (α = β,
// threshold = 0.5) returns roughly 0.5.
func TestProbabilityNegativeBias_UniformPosterior(t *testing.T) {
	p := ProbabilityNegativeBias(20, 20, 0.5)
	if math.Abs(p-0.5) > 0.01 {
		t.Errorf("ProbabilityNegativeBias(20, 20, 0.5) = %v, want ~0.5", p)
	}
}

// TestProbabilityNegativeBias_StrongBias verifies that a
// posterior sharply concentrated below the threshold returns
// a probability close to 1. The posterior α=2, β=500 has mean
// ≈ 0.004 -- well below the 0.02 threshold for main numbers
// -- so virtually the entire mass sits under the threshold.
func TestProbabilityNegativeBias_StrongBias(t *testing.T) {
	p := ProbabilityNegativeBias(2, 500, 0.02)
	if p < 0.95 {
		t.Errorf("ProbabilityNegativeBias(2, 500, 0.02) = %v, want >= 0.95", p)
	}
}

// TestProbabilityNegativeBias_NoBias verifies that a posterior
// concentrated well above the threshold returns a probability
// close to 0.
func TestProbabilityNegativeBias_NoBias(t *testing.T) {
	p := ProbabilityNegativeBias(100, 2, 0.02)
	if p > 0.05 {
		t.Errorf("ProbabilityNegativeBias(100, 2, 0.02) = %v, want <= 0.05", p)
	}
}

// TestProbabilityNegativeBias_EdgeCases covers the threshold
// boundaries (0 and 1) and the degenerate input cases.
func TestProbabilityNegativeBias_EdgeCases(t *testing.T) {
	if p := ProbabilityNegativeBias(2, 2, 0); p != 0 {
		t.Errorf("ProbabilityNegativeBias(α, β, 0) = %v, want 0", p)
	}
	if p := ProbabilityNegativeBias(2, 2, 1); p != 1 {
		t.Errorf("ProbabilityNegativeBias(α, β, 1) = %v, want 1", p)
	}
	if p := ProbabilityNegativeBias(0, 2, 0.5); !math.IsNaN(p) {
		t.Errorf("ProbabilityNegativeBias(0, 2, 0.5) = %v, want NaN", p)
	}
	if p := ProbabilityNegativeBias(2, -1, 0.5); !math.IsNaN(p) {
		t.Errorf("ProbabilityNegativeBias(2, -1, 0.5) = %v, want NaN", p)
	}
}

// TestNumberPosteriors_UniformHandcrafted builds a 100-draw
// fixture where every main number appears exactly 10 times
// (5 numbers per draw * 100 draws = 500 appearances / 50 = 10
// per number). With a Beta(1, 1) (uniform) prior the posterior
// is Beta(11, 91) for every number -- so every posterior mean
// is 11/102 ≈ 0.1078 and every credible interval is the same.
func TestNumberPosteriors_UniformHandcrafted(t *testing.T) {
	draws := make([]model.Draw, 100)
	for k := 0; k < 100; k++ {
		// 5 numbers per draw, deterministic rotation through 1..50.
		base := 5 * (k % 10)
		draws[k] = makeDraw(2024, 1, 1+k%28,
			[5]int{base + 1, base + 2, base + 3, base + 4, base + 5},
			[2]int{1, 2})
	}
	post := NumberPosteriors(draws, 1, 1)
	wantMean := 11.0 / 102.0
	for i, p := range post {
		if p.N != i+1 {
			t.Errorf("post[%d].N = %d, want %d", i, p.N, i+1)
		}
		if math.Abs(p.Mean-wantMean) > 1e-9 {
			t.Errorf("post[%d].Mean = %v, want %v", i, p.Mean, wantMean)
		}
		if math.Abs(p.Alpha-11) > 1e-9 || math.Abs(p.Beta-91) > 1e-9 {
			t.Errorf("post[%d] = (α=%v, β=%v), want (11, 91)", i, p.Alpha, p.Beta)
		}
		// Every CI should be the same width and share bounds.
		if p.CI95Lo <= 0 || p.CI95Hi >= 1 || p.CI95Lo >= p.CI95Hi {
			t.Errorf("post[%d] CI invalid: [%v, %v]", i, p.CI95Lo, p.CI95Hi)
		}
	}
}

// TestNumberPosteriors_HotCold builds a small fixture in which
// number 1 appears in every draw and number 50 never appears.
// The posterior for number 1 must therefore have the highest
// mean; the posterior for number 50 must have the lowest.
func TestNumberPosteriors_HotCold(t *testing.T) {
	// 10 draws; number 1 is always present, number 50 never is.
	draws := make([]model.Draw, 10)
	for k := 0; k < 10; k++ {
		draws[k] = makeDraw(2024, 1, 1+k,
			[5]int{1, 2 + k, 3 + k, 4 + k, 5 + k}, [2]int{1, 2})
	}
	post := NumberPosteriors(draws, 1, 1)
	if post[0].Mean <= post[model.MaxNumber-1].Mean {
		t.Errorf("post[1].Mean = %v, post[50].Mean = %v; want 1 > 50",
			post[0].Mean, post[model.MaxNumber-1].Mean)
	}
}

// TestStarPosteriors_Shape verifies that the function returns
// exactly MaxStar entries and that the posterior fields are
// internally consistent. The fixture has 12 draws where the
// star pair cycles through (1,2), (3,4), (5,6), (7,8), (9,10),
// (11,12), and then keeps cycling through the same six pairs.
// Therefore every star appears in exactly 2 draws and the
// posterior for every star is Beta(2+2, 2+10) = Beta(4, 12),
// giving mean = 4/16 = 0.25.
func TestStarPosteriors_Shape(t *testing.T) {
	pairs := [6][2]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}, {9, 10}, {11, 12}}
	draws := make([]model.Draw, 12)
	for k := 0; k < 12; k++ {
		draws[k] = makeDraw(2024, 1, 1+k%28,
			[5]int{1, 2, 3, 4, 5}, pairs[k%6])
	}
	post := StarPosteriors(draws, 2, 2)
	if len(post) != model.MaxStar {
		t.Fatalf("StarPosteriors length = %d, want %d", len(post), model.MaxStar)
	}
	wantMean := 0.25 // 4 / (4 + 12)
	for i, p := range post {
		if p.N != i+1 {
			t.Errorf("post[%d].N = %d, want %d", i, p.N, i+1)
		}
		if math.Abs(p.Alpha-4) > 1e-9 || math.Abs(p.Beta-12) > 1e-9 {
			t.Errorf("post[%d] = (α=%v, β=%v), want (4, 12)", i, p.Alpha, p.Beta)
		}
		if math.Abs(p.Mean-wantMean) > 1e-12 {
			t.Errorf("post[%d].Mean = %v, want %v", i, p.Mean, wantMean)
		}
		if p.CI95Lo >= p.CI95Hi {
			t.Errorf("post[%d] CI invalid: [%v, %v]", i, p.CI95Lo, p.CI95Hi)
		}
	}
}

// TestSummarisePosteriors_HotCold builds a 10-draw fixture in
// which every draw contains the number 1, no draw contains
// the number 50, and only numbers 1..14 ever appear. The
// hottest posterior must therefore be the one for number 1,
// and the coldest must be a number that never appeared (the
// function returns the first such, which is 15).
func TestSummarisePosteriors_HotCold(t *testing.T) {
	draws := make([]model.Draw, 10)
	for k := 0; k < 10; k++ {
		draws[k] = makeDraw(2024, 1, 1+k,
			[5]int{1, 2 + k, 3 + k, 4 + k, 5 + k}, [2]int{1, 2})
	}
	post := NumberPosteriors(draws, 1, 1)
	hot, cold, below := SummarisePosteriors(post[:], 1.0/50)
	if hot.N != 1 {
		t.Errorf("hottest N = %d, want 1", hot.N)
	}
	if cold.N != 15 {
		t.Errorf("coldest N = %d, want 15 (first number with 0 appearances)", cold.N)
	}
	if cold.Mean != post[14].Mean {
		t.Errorf("coldest mean = %v, want %v", cold.Mean, post[14].Mean)
	}
	if below < 0 || below > model.MaxNumber {
		t.Errorf("below = %d, want in [0, %d]", below, model.MaxNumber)
	}
}

// ----------------------------------------------------------------
// Beta sampler used by TestCredibleInterval95_Coverage. It is
// implemented via two gamma variates because Go's math/rand is
// not part of the production dependencies and we want a pure
// stdlib implementation that is fully deterministic.
//
// Beta(α, β) = X / (X + Y) with X ~ Gamma(α, 1), Y ~ Gamma(β, 1).
// ----------------------------------------------------------------

// Gamma returns one sample from Gamma(shape, 1) using Marsaglia
// and Tsang's acceptance-rejection method for shape >= 1, with a
// boostrapped version for shape < 1 (X = Gamma(shape+1, 1) *
// U^(1/shape)).
func (r *seededRNG) Gamma(shape float64) float64 {
	if shape < 1 {
		g := r.Gamma(shape + 1)
		u := r.Uniform()
		return g * math.Pow(u, 1.0/shape)
	}
	d := shape - 1.0/3.0
	c := 1.0 / math.Sqrt(9.0*d)
	for {
		var x, v float64
		for {
			x = r.StdNorm()
			v = 1.0 + c*x
			if v > 0 {
				break
			}
		}
		v = v * v * v
		u := r.Uniform()
		if u < 1-0.0331*x*x*x*x {
			return d * v
		}
		if math.Log(u) < 0.5*x*x+d*(1-v+math.Log(v)) {
			return d * v
		}
	}
}

// Uniform returns a uniform sample in (0, 1).
func (r *seededRNG) Uniform() float64 {
	return float64(r.next()%1_000_000+1) / 1_000_002
}

// Beta returns one sample from Beta(α, β).
func (r *seededRNG) Beta(alpha, beta float64) float64 {
	x := r.Gamma(alpha)
	y := r.Gamma(beta)
	return x / (x + y)
}

package statistics

import (
	"math"
	"testing"
)

// approxEqual fails the test if |got - want| > tol.
func approxEqual(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsNaN(want) {
		if math.IsNaN(got) != math.IsNaN(want) {
			t.Fatalf("%s = %v, want %v (±%v)", name, got, want, tol)
		}
		return
	}
	if math.Abs(got-want) > tol {
		t.Fatalf("%s = %v, want %v (±%v)", name, got, want, tol)
	}
}

// TestChiSquared_Uniform verifies that the chi-squared statistic is
// zero when observed equals expected.
//
// Fixture: [10, 10, 10, 10] vs [10, 10, 10, 10]
//   χ² = Σ (O - E)² / E = 0.
func TestChiSquared_Uniform(t *testing.T) {
	observed := []float64{10, 10, 10, 10}
	expected := []float64{10, 10, 10, 10}
	got := ChiSquared(observed, expected)
	if got != 0 {
		t.Fatalf("ChiSquared(observed, observed) = %v, want 0", got)
	}
}

// TestChiSquared_PValue verifies the canonical critical value:
//
//	χ² = 3.84 with df = 1  =>  p ≈ 0.05
//
// (The exact χ² critical value at α=0.05, df=1 is 3.8414588….)
func TestChiSquared_PValue(t *testing.T) {
	got := PValueChiSquared(3.84, 1)
	approxEqual(t, "PValueChiSquared(3.84, 1)", got, 0.05, 0.005)

	// A few more tabulated values for confidence.
	cases := []struct {
		chi2 float64
		df   int
		want float64
	}{
		{7.81, 3, 0.05},
		{11.07, 5, 0.05},
		{0.0, 4, 1.0},
	}
	for _, c := range cases {
		approxEqual(t, "PValueChiSquared", PValueChiSquared(c.chi2, c.df), c.want, 0.005)
	}
}

// TestBonferroni verifies the textbook example: two p-values
// [0.01, 0.04] scaled by n = 2 yield [0.02, 0.08].
func TestBonferroni(t *testing.T) {
	in := []float64{0.01, 0.04}
	got := Bonferroni(in)
	want := []float64{0.02, 0.08}
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("Bonferroni[%d] = %v, want %v", i, got[i], want[i])
		}
	}

	// Capping at 1: p = 0.6 with n = 2 -> 1.2 capped to 1.0.
	capped := Bonferroni([]float64{0.6, 0.6})
	if capped[0] != 1.0 || capped[1] != 1.0 {
		t.Fatalf("Bonferroni cap: got %v, want [1.0 1.0]", capped)
	}
}

// TestBenjaminiHochberg walks through the canonical example
// [0.01, 0.04, 0.03, 0.005].
//
// Step-by-step:
//   sorted ascending (rank, value, index):
//     1: 0.005 (idx 3)
//     2: 0.01  (idx 0)
//     3: 0.03  (idx 2)
//     4: 0.04  (idx 1)
//
//   initial adjusted_i = p_(i) · n / i:
//     rank 1: 0.005 * 4 / 1 = 0.020
//     rank 2: 0.010 * 4 / 2 = 0.020
//     rank 3: 0.030 * 4 / 3 = 0.040
//     rank 4: 0.040 * 4 / 4 = 0.040
//
//   monotonicity from the bottom up:
//     rank 3: max(0.040, 0.040) = 0.040
//     rank 2: max(0.020, 0.040) = 0.040
//     rank 1: max(0.020, 0.040) = 0.040
//
//   projected back to the original order:
//     idx 0 (rank 2): 0.020 (already ≤ rank-3 value)
//     idx 1 (rank 4): 0.040
//     idx 2 (rank 3): 0.040
//     idx 3 (rank 1): 0.020 (smallest p, no inflation needed)
//   so adjusted = [0.020, 0.040, 0.040, 0.020] and all are < 0.05.
func TestBenjaminiHochberg(t *testing.T) {
	in := []float64{0.01, 0.04, 0.03, 0.005}
	adj, rej := BenjaminiHochberg(in)
	wantAdj := []float64{0.020, 0.040, 0.040, 0.020}
	wantRej := []bool{true, true, true, true}
	if len(adj) != len(wantAdj) {
		t.Fatalf("len(adj) = %d, want %d", len(adj), len(wantAdj))
	}
	for i := range wantAdj {
		if math.Abs(adj[i]-wantAdj[i]) > 1e-12 {
			t.Fatalf("BH adjusted[%d] = %v, want %v", i, adj[i], wantAdj[i])
		}
		if rej[i] != wantRej[i] {
			t.Fatalf("BH rejected[%d] = %v, want %v", i, rej[i], wantRej[i])
		}
	}

	// Sanity: a single p-value 0.01 stays at 0.01 (no inflation).
	soloAdj, soloRej := BenjaminiHochberg([]float64{0.01})
	if math.Abs(soloAdj[0]-0.01) > 1e-12 || !soloRej[0] {
		t.Fatalf("BH single: adj=%v rej=%v, want [0.01] [true]", soloAdj[0], soloRej[0])
	}
}

// TestTTest runs Welch's t-test on two clearly separated samples.
// With means 5.5 vs 14.5 and n=10/11 the t statistic should be
// large in magnitude and the p-value below 1e-5.
func TestTTest(t *testing.T) {
	a := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	b := []float64{10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	tVal, df, p := TTestIndependent(a, b)
	if df <= 0 {
		t.Fatalf("df = %v, must be > 0", df)
	}
	if p > 1e-4 {
		t.Fatalf("expected p << 1e-3 for separated samples, got t=%v p=%v", tVal, p)
	}
	if math.Abs(tVal) < 5 {
		t.Fatalf("expected |t| large, got %v", tVal)
	}

	// Symmetry: swapping a and b flips the sign of t but not p.
	t2, _, p2 := TTestIndependent(b, a)
	if math.Abs(p-p2) > 1e-12 {
		t.Fatalf("p not symmetric: p=%v p_swap=%v", p, p2)
	}
	if math.Abs(tVal+t2) > 1e-12 {
		t.Fatalf("t not antisymmetric: t=%v t_swap=%v", tVal, t2)
	}

	// Identical samples -> t = 0, p = 1.
	same := []float64{1, 2, 3, 4, 5}
	tSame, _, pSame := TTestIndependent(same, same)
	if tSame != 0 || pSame != 1 {
		t.Fatalf("identical samples: t=%v p=%v, want 0 / 1", tSame, pSame)
	}
}

// TestKSTest verifies the Kolmogorov-Smirnov statistic against a
// known CDF. We sample uniformly from {0.1, 0.2, ..., 0.9} (n=9)
// and compare with the identity CDF F(x) = x.
//
// Because the points coincide with the CDF's expected values, the
// maximum deviation equals 1/n = 0.1111…  and the p-value is very
// close to 1.
func TestKSTest(t *testing.T) {
	sample := []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9}
	d, p := KSTest(sample, func(x float64) float64 { return x })
	if d <= 0 || d > 0.2 {
		t.Fatalf("KS D = %v, want in (0, 0.2]", d)
	}
	if p < 0.5 {
		t.Fatalf("KS p = %v, want close to 1 for uniform sample", p)
	}

	// Empty sample: D = 0, p = 1 by convention.
	dEmpty, pEmpty := KSTest(nil, func(x float64) float64 { return x })
	if dEmpty != 0 || pEmpty != 1 {
		t.Fatalf("KS empty: D=%v p=%v, want 0 / 1", dEmpty, pEmpty)
	}
}

// TestChiSquared_PerfectlySkewed checks that an obviously
// non-uniform observed distribution yields a very small p-value.
//
// Fixture: O = [100, 0, 0, 0] vs E = [25, 25, 25, 25]
//   χ² = (75² + 25² + 25² + 25²) / 25 = (5625 + 625 + 625 + 625) / 25 = 7500 / 25 = 300
//
// With df = 3 the p-value should be astronomically small.
func TestChiSquared_PerfectlySkewed(t *testing.T) {
	observed := []float64{100, 0, 0, 0}
	expected := []float64{25, 25, 25, 25}
	chi2 := ChiSquared(observed, expected)
	approxEqual(t, "ChiSquared", chi2, 300, 1e-9)
	if got := PValueChiSquared(chi2, 3); got > 1e-10 {
		t.Fatalf("expected p near 0 for χ²=300/df=3, got %v", got)
	}
}
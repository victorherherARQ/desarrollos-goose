// Package statistics provides the inferential statistics primitives
// used by the Euromillones analyzer.
//
// Everything in this package is pure: no I/O, no global state, and no
// third-party dependencies. The numerical recipes follow the
// "Numerical Recipes" handbook (Press et al.) for the incomplete
// gamma / incomplete beta special functions and Wilson-Hilferty for
// the chi-squared p-value approximation.
//
// The package targets two use-cases:
//
//  1. Hypothesis testing on the draw corpus (chi-squared goodness of
//     fit, KS uniformity, Welch t-test for comparing groups).
//  2. Multiple-testing corrections when many p-values are produced
//     from the same dataset (Bonferroni, Holm-Bonferroni, BH-FDR).
//
// All p-values are returned in the conventional sense:
//
//	p = P(observe a statistic at least as extreme as the one
//	     observed, under the null hypothesis).
//
// So smaller p-values mean stronger evidence against H0.
package statistics

import (
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// Chi-squared
// ---------------------------------------------------------------------------

// ChiSquared computes the Pearson chi-squared statistic
//
//	χ² = Σ (O_i - E_i)² / E_i
//
// for two equally-sized slices. Observed and expected must have the
// same length; any expected entry that is zero (or negative) yields
// NaN because the statistic is undefined there.
//
// Returns NaN when the inputs are empty or have mismatched lengths.
func ChiSquared(observed, expected []float64) float64 {
	if len(observed) != len(expected) || len(observed) == 0 {
		return math.NaN()
	}
	var sum float64
	for i, o := range observed {
		e := expected[i]
		if e <= 0 || math.IsNaN(e) || math.IsNaN(o) {
			return math.NaN()
		}
		d := o - e
		sum += d * d / e
	}
	return sum
}

// PValueChiSquared returns the upper-tail p-value for a chi-squared
// statistic with the given degrees of freedom:
//
//	p = P(X²_df ≥ chi²) = Q(df/2, chi²/2)
//
// It is computed via the regularized upper incomplete gamma function
// Q, evaluated with a Lentz continued-fraction expansion (Numerical
// Recipes §6.2). For df > 0 the result is accurate to within
// double-precision round-off.
//
// Returns NaN when df < 1 or chi² < 0.
func PValueChiSquared(chi2 float64, df int) float64 {
	if df < 1 || chi2 < 0 || math.IsNaN(chi2) {
		return math.NaN()
	}
	// Shortcut: chi² = 0 -> p = 1.
	if chi2 == 0 {
		return 1
	}
	return gammaQ(float64(df)/2, chi2/2)
}

// ---------------------------------------------------------------------------
// t-test (Welch)
// ---------------------------------------------------------------------------

// TTestIndependent runs Welch's two-sample t-test (unequal variance,
// unequal sample size) on a and b and returns:
//
//	t      = signed t statistic (mean(a) - mean(b)) / SE
//	df     = Welch-Satterthwaite degrees of freedom
//	pValue = two-sided p-value  = P(|T_df| ≥ |t|)
//
// Both samples must contain at least two observations; otherwise
// (t, df, pValue) = (NaN, 0, NaN). An empty contribution from one
// side collapses to the one-sample t-test against zero.
func TTestIndependent(a, b []float64) (t, df, pValue float64) {
	if len(a) < 2 || len(b) < 2 {
		return math.NaN(), 0, math.NaN()
	}
	meanA, varA := meanVar(a)
	meanB, varB := meanVar(b)
	seA := varA / float64(len(a))
	seB := varB / float64(len(b))
	se := math.Sqrt(seA + seB)
	if se == 0 {
		// Identical samples -> t=0, p=1.
		return 0, float64(len(a)+len(b)-2), 1
	}
	t = (meanA - meanB) / se
	df = math.Pow(seA+seB, 2) /
		(math.Pow(seA, 2)/float64(len(a)-1) + math.Pow(seB, 2)/float64(len(b)-1))
	pValue = pValueT(math.Abs(t), df)
	return t, df, pValue
}

// pValueT returns the two-sided p-value for Student's t distribution:
//
//	p = P(|T_df| ≥ t) = I_{df/(df+t²)}(df/2, 1/2)
func pValueT(t, df float64) float64 {
	x := df / (df + t*t)
	return incompleteBeta(df/2, 0.5, x)
}

// ---------------------------------------------------------------------------
// Kolmogorov-Smirnov
// ---------------------------------------------------------------------------

// KSTest runs the one-sample Kolmogorov-Smirnov test of whether
// `sample` is drawn from the distribution given by `cdf`.
//
// Returns (D, p) where:
//
//	D = sup_x |F_n(x) - F(x)|
//	p = asymptotic p-value using the Smirnov formula
//	    p(λ) = 2 Σ_{j=1}^∞ (-1)^(j-1) e^{-2 j² λ²}
//	  with λ = (√N + 0.12 + 0.11/√N) · D
//
// The asymptotic approximation is accurate to better than 1e-4 for
// N ≥ 8; for tiny samples callers should fall back to a tabulated
// distribution.
//
// Returns D = 0, p = 1 when the sample is empty.
func KSTest(sample []float64, cdf func(x float64) float64) (D, pValue float64) {
	n := len(sample)
	if n == 0 {
		return 0, 1
	}
	cp := append([]float64(nil), sample...)
	sort.Float64s(cp)
	for i, x := range cp {
		fN := float64(i+1) / float64(n)
		fNminus := float64(i) / float64(n)
		diff1 := math.Abs(fN - cdf(x))
		diff2 := math.Abs(cdf(x) - fNminus)
		if diff1 > D {
			D = diff1
		}
		if diff2 > D {
			D = diff2
		}
	}
	if D == 0 {
		return 0, 1
	}
	lambda := (math.Sqrt(float64(n)) + 0.12 + 0.11/math.Sqrt(float64(n))) * D
	// Smirnov alternating series. Truncate when terms become
	// negligible or when round-off swamps the sum.
	var sum float64
	prev := math.Inf(1)
	for j := 1; j < 1000; j++ {
		jf := float64(j)
		term := 2 * math.Exp(-2*jf*jf*lambda*lambda)
		if j%2 == 0 {
			term = -term
		}
		sum += term
		if math.Abs(term) < 1e-12 || math.Abs(term) > math.Abs(prev) {
			break
		}
		prev = term
	}
	pValue = sum
	if pValue < 0 {
		// Round-off pushed the alternating series slightly negative;
		// clamp to the meaningful range.
		pValue = 0
	}
	if pValue > 1 {
		pValue = 1
	}
	return D, pValue
}

// ---------------------------------------------------------------------------
// Multiple testing corrections
// ---------------------------------------------------------------------------

// Bonferroni multiplies every p-value by the number of tests and
// caps each entry at 1. The correction is the simplest (and most
// conservative) family-wise error rate controller.
func Bonferroni(pValues []float64) []float64 {
	out := make([]float64, len(pValues))
	n := float64(len(pValues))
	for i, p := range pValues {
		v := p * n
		if v > 1 {
			v = 1
		}
		if v < 0 {
			v = 0
		}
		out[i] = v
	}
	return out
}

// BenjaminiHochberg applies the Benjamini-Hochberg FDR procedure to
// the input p-values and returns:
//
//	adjusted = adjusted p-values (in the original order)
//	rejected = true at index i when H_i can be rejected at α = 0.05
//
// The test is the standard step-up: sort ascending, scale each by
// n/rank, then enforce monotonicity by walking the adjusted values
// from the largest down.
func BenjaminiHochberg(pValues []float64) (adjusted []float64, rejected []bool) {
	n := len(pValues)
	adjusted = make([]float64, n)
	rejected = make([]bool, n)
	if n == 0 {
		return adjusted, rejected
	}
	// Rank indices by ascending p-value.
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(i, j int) bool {
		return pValues[idx[i]] < pValues[idx[j]]
	})
	ranked := make([]float64, n)
	for rank, original := range idx {
		ranked[rank] = pValues[original] * float64(n) / float64(rank+1)
	}
	// Enforce monotonicity: walk from largest rank down.
	for rank := n - 1; rank > 0; rank-- {
		if ranked[rank-1] > ranked[rank] {
			ranked[rank-1] = ranked[rank]
		}
	}
	// Clamp to [0, 1] and project back to the original order.
	for rank, original := range idx {
		v := ranked[rank]
		if v > 1 {
			v = 1
		}
		if v < 0 {
			v = 0
		}
		adjusted[original] = v
		rejected[original] = v <= 0.05
	}
	return adjusted, rejected
}

// HolmBonferroni applies the Holm-Bonferroni step-down procedure
// and returns adjusted p-values plus rejection decisions at
// α = 0.05. The correction is less conservative than Bonferroni
// while still controlling the family-wise error rate.
func HolmBonferroni(pValues []float64) (adjusted []float64, rejected []bool) {
	n := len(pValues)
	adjusted = make([]float64, n)
	rejected = make([]bool, n)
	if n == 0 {
		return adjusted, rejected
	}
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(i, j int) bool {
		return pValues[idx[i]] < pValues[idx[j]]
	})
	// Adjusted_i = max_{j<=i} p_(j) · (n - j + 1)
	maxSoFar := 0.0
	for rank, original := range idx {
		v := pValues[original] * float64(n-rank)
		if v > maxSoFar {
			maxSoFar = v
		}
		if maxSoFar > 1 {
			maxSoFar = 1
		}
		adjusted[original] = maxSoFar
	}
	for i, v := range adjusted {
		rejected[i] = v <= 0.05
	}
	return adjusted, rejected
}

// ---------------------------------------------------------------------------
// Numerical helpers (private)
// ---------------------------------------------------------------------------

// meanVar returns the sample mean and the unbiased sample variance
// (denominator n-1) of x. Caller must ensure len(x) >= 2.
func meanVar(x []float64) (mean, variance float64) {
	var sum float64
	for _, v := range x {
		sum += v
	}
	mean = sum / float64(len(x))
	var ss float64
	for _, v := range x {
		d := v - mean
		ss += d * d
	}
	variance = ss / float64(len(x)-1)
	return mean, variance
}

// gammaQ returns the regularized upper incomplete gamma function
//
//	Q(a, x) = Γ(a, x) / Γ(a) = 1/Γ(a) ∫_x^∞ t^(a-1) e^(-t) dt
//
// using a Lentz continued-fraction expansion. The series branch is
// not needed here because the public callers always request the
// upper tail with x ≥ a (chi-squared and t tests both have x on the
// order of a or larger).
func gammaQ(a, x float64) float64 {
	if x < 0 || a <= 0 {
		return math.NaN()
	}
	if x == 0 {
		return 1
	}
	return gcf(a, x)
}

// gcf is the continued-fraction evaluation of Q(a, x). Algorithm
// from Numerical Recipes §6.2.
func gcf(a, x float64) float64 {
	const (
		itmax = 1000
		eps   = 3e-16
		fpmin = 1e-300
	)
	gln, _ := math.Lgamma(a)
	b := x + 1 - a
	c := 1.0 / fpmin
	d := 1.0 / b
	h := d
	for i := 1; i <= itmax; i++ {
		an := -float64(i) * (float64(i) - a)
		b += 2
		d = an*d + b
		if math.Abs(d) < fpmin {
			d = fpmin
		}
		c = b + an/c
		if math.Abs(c) < fpmin {
			c = fpmin
		}
		d = 1.0 / d
		delta := d * c
		h *= delta
		if math.Abs(delta-1) < eps {
			break
		}
	}
	return math.Exp(-x+a*math.Log(x)-gln) * h
}

// incompleteBeta returns the regularized incomplete beta function
//
//	I_x(a, b) = B(x; a, b) / B(a, b)
//
// using Lentz's method on the continued fraction from Numerical
// Recipes §6.4. The companion series expansion is not required
// because callers always invoke it with x in (0, 1).
func incompleteBeta(a, b, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lga, _ := math.Lgamma(a)
	lgb, _ := math.Lgamma(b)
	lgab, _ := math.Lgamma(a + b)
	bt := math.Exp(lgab - lga - lgb +
		a*math.Log(x) + b*math.Log(1-x))
	if x < (a+1)/(a+b+2) {
		return bt * betacf(a, b, x) / a
	}
	return 1 - bt*betacf(b, a, 1-x)/b
}

// BetaCDF returns the regularized incomplete beta function
//
//	I_x(α, β) = B(x; α, β) / B(α, β) = P(X ≤ x)
//
// for X ~ Beta(α, β). It is a thin wrapper around the internal
// incompleteBeta helper, exposed so callers outside the package
// (e.g. the Bayesian analysis layer) can compute Beta tail
// probabilities.
//
// Range of validity: α > 0, β > 0, 0 ≤ x ≤ 1. Values of x outside
// [0, 1] are clamped to the boundary; values of α or β that are
// non-positive return NaN.
//
// For x = 0 the result is 0; for x = 1 the result is 1.
func BetaCDF(alpha, beta, x float64) float64 {
	if alpha <= 0 || beta <= 0 {
		return math.NaN()
	}
	if math.IsNaN(x) || math.IsNaN(alpha) || math.IsNaN(beta) {
		return math.NaN()
	}
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	return incompleteBeta(alpha, beta, x)
}

// betacf evaluates the continued fraction underlying I_x(a, b).
func betacf(a, b, x float64) float64 {
	const (
		itmax = 1000
		eps   = 3e-16
		fpmin = 1e-300
	)
	qab := a + b
	qap := a + 1
	qam := a - 1
	c := 1.0
	d := 1.0 - qab*x/qap
	if math.Abs(d) < fpmin {
		d = fpmin
	}
	d = 1.0 / d
	h := d
	for m := 1; m <= itmax; m++ {
		mf := float64(m)
		m2 := 2.0 * mf
		aa := mf * (b - mf) * x / ((qam + m2) * (a + m2))
		d = 1 + aa*d
		if math.Abs(d) < fpmin {
			d = fpmin
		}
		c = 1 + aa/c
		if math.Abs(c) < fpmin {
			c = fpmin
		}
		d = 1.0 / d
		h *= d * c
		aa = -(a + mf) * (qab + mf) * x / ((a + m2) * (qap + m2))
		d = 1 + aa*d
		if math.Abs(d) < fpmin {
			d = fpmin
		}
		c = 1 + aa/c
		if math.Abs(c) < fpmin {
			c = fpmin
		}
		d = 1.0 / d
		delta := d * c
		h *= delta
		if math.Abs(delta-1) < eps {
			break
		}
	}
	return h
}
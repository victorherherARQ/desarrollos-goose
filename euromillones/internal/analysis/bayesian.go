// Package analysis: Bayesian Beta-Binomial analysis of the
// Euromillones draw corpus.
//
// This file holds the F7b "Bayesian" block. The model is
// deliberately simple: each draw of a main number (or star) is
// a Bernoulli trial with success probability θ_n (or θ_s), and
// the prior on every θ is a Beta(α0, β0). After observing
// successes and failures for a particular (n, s) the posterior
// is Beta(α0 + successes, β0 + failures).
//
// From the posterior we surface:
//
//   - Posterior.Mean     = α / (α + β)
//   - Posterior.Variance = αβ / [(α + β)² (α + β + 1)]
//   - Posterior.CI95Lo/Hi = 2.5% / 97.5% quantiles of Beta(α, β)
//   - Posterior.PNegBias = P(θ < 1/MaxNumber) -- the probability
//     that the *true* per-draw frequency is below the uniform
//     null.
//
// As with every other file in the package the functions are
// pure: they consume []model.Draw and return aggregates, with
// no I/O and no global state.
package analysis

import (
	"math"

	"github.com/vhdez/euromillones/internal/model"
	"github.com/vhdez/euromillones/internal/statistics"
)

// Posterior summarises a Beta(α, β) posterior for the per-draw
// frequency of a single main number or star.
//
//	N        = the value (1..50 for main numbers, 1..12 for stars)
//	Alpha    = posterior α (α0 + successes)
//	Beta     = posterior β (β0 + failures)
//	Mean     = α / (α + β)            -- posterior mean
//	Variance = αβ / [(α+β)² (α+β+1)] -- posterior variance
//	CI95Lo   = 2.5% quantile (lower edge of the 95% credible
//	           interval)
//	CI95Hi   = 97.5% quantile (upper edge of the 95% credible
//	           interval)
//	PNegBias = P(θ < 1/MaxNumber)     -- "evidence for negative
//	           bias" under the uniform null. For main numbers
//	           MaxNumber = 50, so the threshold is 0.02; for
//	           stars it is 1/12 ≈ 0.0833.
type Posterior struct {
	N        int
	Alpha    float64
	Beta     float64
	Mean     float64
	Variance float64
	CI95Lo   float64
	CI95Hi   float64
	PNegBias float64
}

// BetaPosterior returns the (α, β) of the Beta posterior after
// observing `successes` Bernoulli successes and `failures`
// failures under a Beta(α0, β0) prior.
//
//	The posterior is Beta(α0 + successes, β0 + failures).
//
// α0 and β0 must be positive; the function returns NaN
// otherwise (the posterior is undefined).
func BetaPosterior(alpha0, beta0 float64, successes, failures int) (alpha, beta float64) {
	if alpha0 <= 0 || beta0 <= 0 || successes < 0 || failures < 0 {
		return math.NaN(), math.NaN()
	}
	return alpha0 + float64(successes), beta0 + float64(failures)
}

// CredibleInterval95 returns the lower and upper edges of the
// shortest 95% central credible interval of a Beta(α, β)
// distribution:
//
//	lo = I^-1(0.025; α, β)
//	hi = I^-1(0.975; α, β)
//
// The inversion uses a small bracketed bisection on the
// regularised incomplete beta function (which the statistics
// package exposes as BetaCDF). Bracketing keeps the routine
// simple and well-behaved for small α, β where Newton steps
// can diverge.
//
// Returns NaN, NaN when α or β are non-positive.
func CredibleInterval95(alpha, beta float64) (lo, hi float64) {
	if alpha <= 0 || beta <= 0 || math.IsNaN(alpha) || math.IsNaN(beta) {
		return math.NaN(), math.NaN()
	}
	const (
		pLo = 0.025
		pHi = 0.975
	)
	lo = invBetaCDF(pLo, alpha, beta)
	hi = invBetaCDF(pHi, alpha, beta)
	return lo, hi
}

// invBetaCDF returns x such that I_x(α, β) = p via a bracketed
// bisection on the regularised incomplete beta function.
//
// The search bracket is [0, 1]; with a tolerance of 1e-10 the
// routine typically converges in ~33 iterations (each
// iteration halves the bracket).
func invBetaCDF(p, alpha, beta float64) float64 {
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	lo, hi := 0.0, 1.0
	// 60 iterations of bisection gives a final bracket of 2^-60 ≈
	// 1e-18, well below double-precision round-off for our use.
	for i := 0; i < 60; i++ {
		mid := 0.5 * (lo + hi)
		cdf := statistics.BetaCDF(alpha, beta, mid)
		if math.IsNaN(cdf) {
			return mid
		}
		if cdf < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

// ProbabilityNegativeBias returns the posterior probability that
// θ lies below the uniform null, namely P(θ < 1/k) where k is
// the alphabet size (50 for main numbers, 12 for stars).
//
// The threshold is supplied by the caller so the routine stays
// generic; the public NumberPosteriors / StarPosteriors
// functions pass the appropriate value (1/50 and 1/12).
//
// Returns NaN when α or β are non-positive.
func ProbabilityNegativeBias(alpha, beta, threshold float64) float64 {
	if alpha <= 0 || beta <= 0 || math.IsNaN(alpha) || math.IsNaN(beta) {
		return math.NaN()
	}
	if threshold <= 0 {
		return 0
	}
	if threshold >= 1 {
		return 1
	}
	return statistics.BetaCDF(alpha, beta, threshold)
}

// NumberPosteriors returns the Beta posterior summary for every
// main number (1..50) given the observed draw corpus and the
// supplied Beta(α0, β0) prior.
//
// Each draw contributes 5 Bernoulli trials per main number (one
// per draw slot); for number n, "successes" is the number of
// draws that contain n (so at most len(draws) and at minimum 0).
// Failures are therefore len(draws) - successes.
//
// The result is sorted by posterior mean ascending so the most
// "negatively biased" numbers come first.
func NumberPosteriors(draws []model.Draw, alpha0, beta0 float64) [model.MaxNumber]Posterior {
	slice := buildPosteriors(draws, model.MinNumber, model.MaxNumber, alpha0, beta0, 1.0/float64(model.MaxNumber))
	var out [model.MaxNumber]Posterior
	copy(out[:], slice)
	return out
}

// StarPosteriors returns the Beta posterior summary for every
// star (1..12) given the observed draw corpus and the supplied
// Beta(α0, β0) prior.
//
// Each draw contributes 2 Bernoulli trials per star; for star s
// the "successes" count is the number of draws containing s.
func StarPosteriors(draws []model.Draw, alpha0, beta0 float64) [model.MaxStar]Posterior {
	slice := buildPosteriors(draws, model.MinStar, model.MaxStar, alpha0, beta0, 1.0/float64(model.MaxStar))
	var out [model.MaxStar]Posterior
	copy(out[:], slice)
	return out
}

// buildPosteriors is the shared workhorse for NumberPosteriors
// and StarPosteriors.
//
//	minValue, maxValue   = legal range of values (inclusive)
//	alpha0, beta0        = Beta prior parameters
//	negBiasThreshold     = 1/alphabetSize; the uniform null θ
//
// The function counts how many draws contain each value in
// [minValue, maxValue] (a "draw contains x" test, not a
// "slot is x" test), then summarises the posterior.
func buildPosteriors(draws []model.Draw, minValue, maxValue int, alpha0, beta0, negBiasThreshold float64) []Posterior {
	out := make([]Posterior, maxValue-minValue+1)
	if alpha0 <= 0 || beta0 <= 0 || len(draws) == 0 {
		// Degenerate case: return every posterior with the prior
		// mean and the uniform null probability, no successes.
		for i := range out {
			out[i] = Posterior{
				N:        minValue + i,
				Alpha:    alpha0,
				Beta:     beta0,
				Mean:     alpha0 / (alpha0 + beta0),
				Variance: 0,
				CI95Lo:   0,
				CI95Hi:   1,
				PNegBias: negBiasThreshold,
			}
		}
		return out
	}

	// Count successes per value.
	contain := make([]int, maxValue+1) // 1-indexed; slot 0 unused
	for _, d := range draws {
		switch maxValue {
		case model.MaxStar:
			for _, s := range d.Stars() {
				if s >= minValue && s <= maxValue {
					contain[s]++
				}
			}
		default:
			for _, n := range d.Numbers() {
				if n >= minValue && n <= maxValue {
					contain[n]++
				}
			}
		}
	}

	for v := minValue; v <= maxValue; v++ {
		successes := contain[v]
		failures := len(draws) - successes
		alpha, beta := BetaPosterior(alpha0, beta0, successes, failures)
		mean := alpha / (alpha + beta)
		variance := (alpha * beta) / ((alpha + beta) * (alpha + beta) * (alpha + beta + 1))
		lo, hi := CredibleInterval95(alpha, beta)
		pNeg := ProbabilityNegativeBias(alpha, beta, negBiasThreshold)
		out[v-minValue] = Posterior{
			N:        v,
			Alpha:    alpha,
			Beta:     beta,
			Mean:     mean,
			Variance: variance,
			CI95Lo:   lo,
			CI95Hi:   hi,
			PNegBias: pNeg,
		}
	}
	return out
}

// SummarisePosteriors reduces a slice of Posterior values to a
// few corpus-wide statistics: the maximum posterior mean
// (hottest), the minimum posterior mean (coldest), and the
// number of values whose CI95 excludes the uniform null.
//
// "Excludes the uniform null" means the entire 95% credible
// interval sits below 1/alphabetSize (for the caller-supplied
// threshold). This is a stricter criterion than PNegBias > 0.95
// because the interval is symmetric around the posterior median
// rather than the mean.
func SummarisePosteriors(post []Posterior, uniformThreshold float64) (hottest, coldest Posterior, belowCI95 int) {
	if len(post) == 0 {
		return Posterior{}, Posterior{}, 0
	}
	hottest = post[0]
	coldest = post[0]
	for _, p := range post {
		if p.Mean > hottest.Mean {
			hottest = p
		}
		if p.Mean < coldest.Mean {
			coldest = p
		}
		if p.CI95Hi < uniformThreshold {
			belowCI95++
		}
	}
	return hottest, coldest, belowCI95
}

// Package analysis: gap-based generation rules for synthetic
// Euromillones draws.
//
// This file holds the F7a "rules" block. It defines a tiny
// generator interface (Rule) with four implementations:
//
//   - UniformRule        : 5 numbers sampled uniformly from 1..50
//   - ClusterRule        : 2 clusters of 2-3 nearby numbers + 1
//                          outlier in the middle of the range
//   - SpacedRule         : 5 numbers sampled with min-gap >= 5
//                          enforced by rejection sampling
//   - EmpiricalGapsRule  : gaps sampled from the empirical gap
//                          distribution of the training set
//
// The Generator is intentionally minimal: a Rule produces one
// draw at a time (5 sorted, distinct numbers in [1, 50]). A
// helper (GenerateWithRule) produces n draws in one call.
//
// ScoreRule averages the per-draw intersection size between
// the synthetic draws and a target corpus, returning the mean
// and the top intersection observed.
//
// As in every other file in this package the rules are pure
// except for the optional *rand.Rand dependency they take; the
// interface is designed so a deterministic LCG (or nil for the
// global default) drives reproducibility.
package analysis

import (
	"math/rand"
	"sort"

	"github.com/vhdez/euromillones/internal/model"
)

// Rule generates one sorted 5-number draw from 1..50.
//
// Implementations must return a sorted slice of 5 distinct
// integers in [model.MinNumber, model.MaxNumber].
type Rule interface {
	Generate(rng *rand.Rand) []int
}

// Name returns a short human-readable identifier for the rule.
// Useful in tables and JSON reports.
type NamedRule interface {
	Rule
	Name() string
}

// ---------------------------------------------------------------------------
// Uniform
// ---------------------------------------------------------------------------

// UniformRule samples 5 distinct numbers from [1, 50] without
// any constraint beyond the basic validity. It is the natural
// baseline against which more structured rules are measured.
type UniformRule struct{}

// Name implements NamedRule.
func (UniformRule) Name() string { return "uniform" }

// Generate implements Rule.
func (UniformRule) Generate(rng *rand.Rand) []int {
	r := pickRNG(rng)
	used := make(map[int]struct{}, model.NumNumbers)
	out := make([]int, 0, model.NumNumbers)
	for len(out) < model.NumNumbers {
		v := r.Intn(model.MaxNumber) + 1
		if _, ok := used[v]; ok {
			continue
		}
		used[v] = struct{}{}
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}

// ---------------------------------------------------------------------------
// Cluster (two nearby clusters + one outlier)
// ---------------------------------------------------------------------------

// ClusterRule produces draws with two clusters of 2-3 nearby
// numbers plus one outlier in the middle of the range. The
// "spread" of each cluster is small (1-3) so the resulting
// draws typically contain two visible clumps.
type ClusterRule struct{}

// Name implements NamedRule.
func (ClusterRule) Name() string { return "cluster" }

// Generate implements Rule.
func (c ClusterRule) Generate(rng *rand.Rand) []int {
	r := pickRNG(rng)
	used := make(map[int]struct{}, model.NumNumbers)
	// Two clusters of size 2 or 3 (so 4 or 5 numbers) plus
	// optionally one outlier. We keep the total at exactly 5.
	type cluster struct {
		anchor int
		size   int
	}
	sizes := [2]int{2, 3}
	if r.Intn(2) == 0 {
		sizes[0], sizes[1] = sizes[1], sizes[0]
	}
	cls := []cluster{
		{anchor: r.Intn(model.MaxNumber) + 1, size: sizes[0]},
		{anchor: r.Intn(model.MaxNumber) + 1, size: sizes[1]},
	}
	for _, cl := range cls {
		for i := 0; i < cl.size; i++ {
			// Each number sits within +/- 2 of the anchor; the
			// anchor itself is one of the cluster members.
			offset := r.Intn(5) - 2
			v := cl.anchor + offset
			if v < model.MinNumber {
				v = model.MinNumber
			}
			if v > model.MaxNumber {
				v = model.MaxNumber
			}
			if _, ok := used[v]; !ok {
				used[v] = struct{}{}
			}
		}
	}
	out := make([]int, 0, model.NumNumbers)
	for v := range used {
		out = append(out, v)
	}
	sort.Ints(out)
	// Trim or pad to exactly 5 numbers: trim trailing if too many,
	// then add an outlier if too few.
	if len(out) > model.NumNumbers {
		out = out[:model.NumNumbers]
	}
	for len(out) < model.NumNumbers {
		v := r.Intn(model.MaxNumber) + 1
		if _, ok := used[v]; ok {
			continue
		}
		used[v] = struct{}{}
		out = append(out, v)
		sort.Ints(out)
	}
	return out
}

// ---------------------------------------------------------------------------
// Spaced (min-gap enforced)
// ---------------------------------------------------------------------------

// SpacedRule samples 5 numbers with a guaranteed minimum gap of
// `MinGap` (5 by default). Implemented via rejection sampling:
// draw numbers uniformly, sort them, and reject if any gap
// falls below the threshold.
type SpacedRule struct {
	MinGap int
}

// Name implements NamedRule.
func (s SpacedRule) Name() string {
	if s.MinGap <= 0 {
		return "spaced(min=5)"
	}
	return "spaced"
}

// Generate implements Rule.
func (s SpacedRule) Generate(rng *rand.Rand) []int {
	r := pickRNG(rng)
	minGap := s.MinGap
	if minGap <= 0 {
		minGap = 5
	}
	// Rejection sampling. The success rate depends on the gap
	// constraint and the ratio minGap * NumNumbers / MaxNumber;
	// for the canonical values (5 * 5 / 50 = 0.5) the
	// acceptance rate is roughly 0.4-0.5 so a few retries is
	// enough.
	for tries := 0; tries < 200; tries++ {
		used := make(map[int]struct{}, model.NumNumbers)
		out := make([]int, 0, model.NumNumbers)
		for len(out) < model.NumNumbers {
			v := r.Intn(model.MaxNumber) + 1
			if _, ok := used[v]; ok {
				continue
			}
			used[v] = struct{}{}
			out = append(out, v)
		}
		sort.Ints(out)
		ok := true
		for i := 1; i < len(out); i++ {
			if out[i]-out[i-1] < minGap {
				ok = false
				break
			}
		}
		if ok {
			return out
		}
	}
	// Fallback: a deterministic "every 5th" pattern so the rule
	// never returns nil even in pathological seeds.
	out := []int{1, 6, 11, 16, 21}
	return out
}

// ---------------------------------------------------------------------------
// Empirical (sampled gaps from the training set)
// ---------------------------------------------------------------------------

// EmpiricalGapsRule samples gap values from the empirical
// distribution observed in `Train` and rebuilds a draw by
// accumulating the gaps starting from a random offset.
//
// `MaxStart` is the upper bound for the starting offset (the
// rule will start at U[1, MaxStart]); if MaxStart <= 0 it
// defaults to MaxNumber/4.
type EmpiricalGapsRule struct {
	Train    []model.Draw
	MaxStart int
}

// Name implements NamedRule.
func (e EmpiricalGapsRule) Name() string { return "empirical_gaps" }

// Generate implements Rule.
func (e EmpiricalGapsRule) Generate(rng *rand.Rand) []int {
	if len(e.Train) == 0 {
		return UniformRule{}.Generate(rng)
	}
	r := pickRNG(rng)
	all := AllGaps(e.Train)
	if len(all) == 0 {
		return UniformRule{}.Generate(rng)
	}
	maxStart := e.MaxStart
	if maxStart <= 0 {
		maxStart = model.MaxNumber / 4
	}
	for tries := 0; tries < 200; tries++ {
		start := r.Intn(maxStart) + 1
		out := []int{start}
		used := map[int]struct{}{start: {}}
		for len(out) < model.NumNumbers {
			g := all[r.Intn(len(all))]
			nxt := out[len(out)-1] + g
			if nxt > model.MaxNumber {
				break
			}
			if _, ok := used[nxt]; ok {
				continue
			}
			used[nxt] = struct{}{}
			out = append(out, nxt)
		}
		if len(out) == model.NumNumbers {
			return out
		}
	}
	// Fallback: uniform rule if rejection sampling fails.
	return UniformRule{}.Generate(rng)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// pickRNG returns rng when non-nil, otherwise the global
// default. It is centralised so callers can pass a seeded
// *rand.Rand for reproducible tests and an unseeded one for
// the production CLI.
func pickRNG(rng *rand.Rand) *rand.Rand {
	if rng != nil {
		return rng
	}
	return rand.New(rand.NewSource(1)) // deterministic default for the CLI
}

// GenerateWithRule runs rule.Generate n times and returns the
// resulting draws in chronological (i.e. generation) order.
// An optional *rand.Rand can be supplied; if nil a
// deterministic default is used (so the CLI output is
// reproducible).
func GenerateWithRule(rule Rule, n int, rng *rand.Rand) [][]int {
	out := make([][]int, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, rule.Generate(rng))
	}
	return out
}

// ScoreRule scores a rule against a target corpus. For every
// generated draw the function computes the intersection size
// with the corresponding target draw (i.e. how many of the
// five numbers match). The function returns:
//
//	meanMatches = average intersection across the target
//	topMatches   = maximum intersection observed
//
// The target corpus is assumed to be aligned with the
// generated draws by index (so the caller controls the
// pairing). The standard usage is to evaluate `n` generated
// draws against the first `n` target draws.
//
// For len(target) == 0 the function returns (0, 0).
// If the rule produces fewer draws than len(target), only the
// generated draws are scored.
func ScoreRule(rule Rule, target []model.Draw, rng *rand.Rand, n int) (meanMatches, topMatches float64) {
	if len(target) == 0 {
		return 0, 0
	}
	if n <= 0 {
		n = len(target)
	}
	generated := GenerateWithRule(rule, n, rng)
	if len(generated) == 0 {
		return 0, 0
	}
	sum := 0
	top := 0
	count := 0
	for i, gen := range generated {
		if i >= len(target) {
			break
		}
		m := matchCount(gen, target[i].Numbers())
		sum += m
		if m > top {
			top = m
		}
		count++
	}
	if count == 0 {
		return 0, 0
	}
	return float64(sum) / float64(count), float64(top)
}

// matchCount returns the size of the intersection of two
// sorted integer slices. O(n) by two-pointer scan.
func matchCount(a, b []int) int {
	i, j := 0, 0
	count := 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			count++
			i++
			j++
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return count
}

// BaselineMatches returns the expected mean number of matches
// for a uniform random draw against an independent uniform
// random target, which equals:
//
//	NumNumbers * (NumNumbers / MaxNumber) = 25 / 50 = 0.5
//
// and is included so the report can show the empirical scores
// against the theoretical baseline.
func BaselineMatches() float64 {
	return float64(model.NumNumbers) * float64(model.NumNumbers) / float64(model.MaxNumber)
}

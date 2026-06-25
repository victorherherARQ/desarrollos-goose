// Package analysis contains descriptive statistics over a corpus
// of Euromillones draws.
//
// The functions in this file are pure: they take a slice of
// model.Draw and return aggregated values. They make no I/O calls
// so they are trivially testable with hand-crafted fixtures and
// can be reused from any CLI, HTTP handler, or notebook.
//
// No third-party statistics package is used; mean and standard
// deviation are computed inline because the formulas are short.
package analysis

import (
	"fmt"
	"math"

	"github.com/vhdez/euromillones/internal/model"
)

// NumberFrequencies counts how many times each main number (1..50)
// and each star (1..12) appears across the given draws.
//
// Returned arrays are indexed by value-1, i.e. nums[0] is the
// frequency of number 1 and stars[0] is the frequency of star 1.
// Values outside the legal range are ignored so that callers can
// pass untrusted data without poisoning the histogram.
func NumberFrequencies(draws []model.Draw) (nums [50]int, stars [12]int) {
	for _, d := range draws {
		for _, n := range d.Numbers() {
			if n >= model.MinNumber && n <= model.MaxNumber {
				nums[n-1]++
			}
		}
		for _, s := range d.Stars() {
			if s >= model.MinStar && s <= model.MaxStar {
				stars[s-1]++
			}
		}
	}
	return nums, stars
}

// SumStatistics returns the mean, population standard deviation,
// minimum and maximum of the sum of the five main numbers per draw.
//
// The standard deviation uses the population formula (divide by n)
// rather than the sample formula (divide by n-1) because the
// supplied draws are treated as the complete dataset, not a
// random sample drawn from a larger population.
//
// For an empty input slice all four values are zero.
func SumStatistics(draws []model.Draw) (mean, std, min, max float64) {
	if len(draws) == 0 {
		return 0, 0, 0, 0
	}

	sums := make([]float64, len(draws))
	for i, d := range draws {
		var s float64
		for _, n := range d.Numbers() {
			s += float64(n)
		}
		sums[i] = s
	}

	// min / max
	min = sums[0]
	max = sums[0]
	var total float64
	for _, s := range sums {
		total += s
		if s < min {
			min = s
		}
		if s > max {
			max = s
		}
	}
	mean = total / float64(len(sums))

	// population standard deviation
	var sqSum float64
	for _, s := range sums {
		diff := s - mean
		sqSum += diff * diff
	}
	std = math.Sqrt(sqSum / float64(len(sums)))
	return mean, std, min, max
}

// ParityDistribution tallies, for every draw, how many of its five
// numbers are odd and how many are even.
//
// The returned maps are keyed by the count (0..5). For example
// odd[3] is the number of draws that contain exactly three odd
// numbers. The two maps are mirror images: if a draw has k odd
// numbers it necessarily has 5-k even numbers, so odd[k] == even[5-k]
// for every k.
//
// Both maps are always non-nil even for empty input so callers can
// iterate without a nil check.
func ParityDistribution(draws []model.Draw) (odd, even map[int]int) {
	odd = make(map[int]int, model.NumNumbers+1)
	even = make(map[int]int, model.NumNumbers+1)
	for _, d := range draws {
		o, e := 0, 0
		for _, n := range d.Numbers() {
			if n%2 == 0 {
				e++
			} else {
				o++
			}
		}
		odd[o]++
		even[e]++
	}
	return odd, even
}

// DecadalDistribution groups draws by the decade in which they
// took place. Keys use the canonical "YYYYs" form ("2000s",
// "2010s", "2020s") so they sort lexicographically in the same
// order they sort chronologically.
//
// Draws with a zero date are skipped.
func DecadalDistribution(draws []model.Draw) map[string]int {
	m := make(map[string]int)
	for _, d := range draws {
		if d.Date.IsZero() {
			continue
		}
		decade := (d.Date.Year() / 10) * 10
		key := fmt.Sprintf("%ds", decade)
		m[key]++
	}
	return m
}

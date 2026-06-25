package analysis

import (
	"math"
	"sort"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// makeDraw is a fixture builder used throughout the tests below.
// Numbers and stars are taken as-is (already sorted, in range) so
// the test focus stays on the analysis layer, not on validation.
func makeDraw(year int, month time.Month, day int, n [5]int, s [2]int) model.Draw {
	return model.Draw{
		Date: time.Date(year, month, day, 0, 0, 0, 0, time.UTC),
		N1:   n[0], N2: n[1], N3: n[2], N4: n[3], N5: n[4],
		S1:   s[0], S2: s[1],
	}
}

// approxEqual compares two float64 values within an absolute
// tolerance. It is used for the statistics assertions where exact
// equality would be too strict.
func approxEqual(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("%s = %v, want %v (±%v)", name, got, want, tol)
	}
}

func TestDescriptive_NumberFrequencies(t *testing.T) {
	// Hand-crafted fixture: we know exactly how many times every
	// number and star must appear, no arithmetic needed.
	draws := []model.Draw{
		// draw 1: 1,2,3,4,5  stars 1,2
		makeDraw(2024, 1, 5, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		// draw 2: 3,7,11,15,19  stars 2,5
		makeDraw(2024, 1, 12, [5]int{3, 7, 11, 15, 19}, [2]int{2, 5}),
		// draw 3: 1,3,7,21,42  stars 1,7
		makeDraw(2024, 1, 19, [5]int{1, 3, 7, 21, 42}, [2]int{1, 7}),
	}

	nums, stars := NumberFrequencies(draws)

	// Per-number expected frequencies:
	// 1 -> 2 (draws 1,3)
	// 2 -> 1
	// 3 -> 3 (draws 1,2,3)
	// 4 -> 1
	// 5 -> 1
	// 7 -> 2 (draws 2,3)
	// 11 -> 1
	// 15 -> 1
	// 19 -> 1
	// 21 -> 1
	// 42 -> 1
	// all others -> 0
	wantNums := map[int]int{
		1: 2, 2: 1, 3: 3, 4: 1, 5: 1,
		7: 2, 11: 1, 15: 1, 19: 1, 21: 1, 42: 1,
	}

	// Total appearances across all numbers must equal 5 * draws.
	total := 0
	for i, c := range nums {
		total += c
		want := wantNums[i+1]
		if c != want {
			t.Errorf("nums[%d] = %d, want %d", i+1, c, want)
		}
	}
	if total != 5*len(draws) {
		t.Errorf("total number appearances = %d, want %d", total, 5*len(draws))
	}

	// Per-star expected:
	// 1 -> 2 (draws 1,3)
	// 2 -> 2 (draws 1,2)
	// 5 -> 1
	// 7 -> 1
	wantStars := map[int]int{1: 2, 2: 2, 5: 1, 7: 1}
	total = 0
	for i, c := range stars {
		total += c
		want := wantStars[i+1]
		if c != want {
			t.Errorf("stars[%d] = %d, want %d", i+1, c, want)
		}
	}
	if total != 2*len(draws) {
		t.Errorf("total star appearances = %d, want %d", total, 2*len(draws))
	}
}

func TestDescriptive_SumStatistics(t *testing.T) {
	// Three draws with hand-picked sums: 15, 20, 25.
	//   mean = 20
	//   var  = ((15-20)^2 + (20-20)^2 + (25-20)^2) / 3 = 50/3
	//   std  = sqrt(50/3) ≈ 4.0825
	//   min  = 15,  max = 25
	draws := []model.Draw{
		makeDraw(2024, 1, 5, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),  // sum 15
		makeDraw(2024, 1, 12, [5]int{1, 2, 3, 4, 10}, [2]int{1, 2}), // sum 20
		makeDraw(2024, 1, 19, [5]int{1, 2, 3, 4, 15}, [2]int{1, 2}), // sum 25
	}

	mean, std, min, max := SumStatistics(draws)

	approxEqual(t, "mean", mean, 20.0, 1e-9)
	approxEqual(t, "std", std, math.Sqrt(50.0/3.0), 1e-9)
	approxEqual(t, "min", min, 15.0, 1e-9)
	approxEqual(t, "max", max, 25.0, 1e-9)
}

func TestDescriptive_SumStatistics_InRange(t *testing.T) {
	// The minimum possible sum (1+2+3+4+5) and maximum possible
	// sum (46+47+48+49+50) define hard bounds that any real data
	// must respect.
	minSum := 1 + 2 + 3 + 4 + 5
	maxSum := 46 + 47 + 48 + 49 + 50

	cases := []struct {
		name  string
		draws []model.Draw
	}{
		{
			name: "all-min draw",
			draws: []model.Draw{
				makeDraw(2024, 1, 5, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
			},
		},
		{
			name: "all-max draw",
			draws: []model.Draw{
				makeDraw(2024, 1, 12, [5]int{46, 47, 48, 49, 50}, [2]int{11, 12}),
			},
		},
		{
			name: "mixed draws",
			draws: []model.Draw{
				makeDraw(2024, 1, 5, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
				makeDraw(2024, 1, 12, [5]int{20, 25, 30, 35, 40}, [2]int{3, 9}),
				makeDraw(2024, 1, 19, [5]int{46, 47, 48, 49, 50}, [2]int{2, 4}),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mean, _, mn, mx := SumStatistics(tc.draws)
			if mn < float64(minSum) || mx > float64(maxSum) {
				t.Fatalf("min/max out of theoretical range: min=%v max=%v (allowed %d..%d)",
					mn, mx, minSum, maxSum)
			}
			if mean < float64(minSum) || mean > float64(maxSum) {
				t.Fatalf("mean out of theoretical range: mean=%v", mean)
			}
		})
	}
}

func TestDescriptive_ParityDistribution(t *testing.T) {
	// Three draws covering pure-odd, pure-even and mixed parity.
	//   draw A: 1,3,5,7,9   -> 5 odd, 0 even
	//   draw B: 2,4,6,8,10  -> 0 odd, 5 even
	//   draw C: 1,4,7,10,49 -> 3 odd, 2 even
	draws := []model.Draw{
		makeDraw(2024, 1, 5, [5]int{1, 3, 5, 7, 9}, [2]int{1, 2}),
		makeDraw(2024, 1, 12, [5]int{2, 4, 6, 8, 10}, [2]int{1, 2}),
		makeDraw(2024, 1, 19, [5]int{1, 4, 7, 10, 49}, [2]int{1, 2}),
	}

	odd, even := ParityDistribution(draws)

	cases := []struct {
		name        string
		m           map[int]int
		key         int
		want        int
		description string
	}{
		{"all-odd draw: odd[5]", odd, 5, 1, "the pure-odd draw"},
		{"all-even draw: odd[0]", odd, 0, 1, "the pure-even draw"},
		{"mixed draw: odd[3]", odd, 3, 1, "the mixed draw (1,7,49)"},
		{"mirror: even[5]", even, 5, 1, "the pure-even draw mirrored"},
		{"mirror: even[0]", even, 0, 1, "the pure-odd draw mirrored"},
		{"mirror: even[2]", even, 2, 1, "the mixed draw mirrored"},
		{"unseen key: odd[4]", odd, 4, 0, "no draw with 4 odd numbers"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.m[tc.key]; got != tc.want {
				t.Errorf("%s = %d, want %d (%s)", tc.name, got, tc.want, tc.description)
			}
		})
	}
}

func TestDescriptive_DecadalDistribution(t *testing.T) {
	draws := []model.Draw{
		makeDraw(2004, 2, 13, [5]int{16, 29, 32, 36, 41}, [2]int{7, 9}),  // 2000s
		makeDraw(2009, 12, 31, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),    // 2000s
		makeDraw(2010, 1, 1, [5]int{6, 7, 8, 9, 10}, [2]int{3, 4}),     // 2010s
		makeDraw(2015, 6, 15, [5]int{11, 12, 13, 14, 15}, [2]int{5, 6}), // 2010s
		makeDraw(2020, 3, 1, [5]int{16, 17, 18, 19, 20}, [2]int{7, 8}),  // 2020s
		makeDraw(2024, 12, 31, [5]int{21, 22, 23, 24, 25}, [2]int{9, 10}), // 2020s
	}

	got := DecadalDistribution(draws)

	want := map[string]int{
		"2000s": 2,
		"2010s": 2,
		"2020s": 2,
	}

	for k, v := range want {
		if got[k] != v {
			t.Errorf("decade %q = %d, want %d", k, got[k], v)
		}
	}

	// Keys must sort chronologically.
	keys := make([]string, 0, len(got))
	for k := range got {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if keys[0] != "2000s" || keys[len(keys)-1] != "2020s" {
		t.Errorf("unexpected decade order: %v", keys)
	}

	// And no other decades sneaked in.
	if len(got) != len(want) {
		t.Errorf("got %d decades (%v), want %d (%v)", len(got), keys, len(want), want)
	}
}

func TestDescriptive_DecadalDistribution_ZeroDate(t *testing.T) {
	// A draw with a zero date must be ignored, not bucketed under
	// year 0 as "-0s" or similar.
	draws := []model.Draw{
		makeDraw(2024, 1, 5, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		{Date: time.Time{}, N1: 1, N2: 2, N3: 3, N4: 4, N5: 5, S1: 1, S2: 2},
	}
	got := DecadalDistribution(draws)
	if len(got) != 1 {
		t.Fatalf("got %d decades, want 1 (zero-date draw must be skipped): %v", len(got), got)
	}
	if got["2020s"] != 1 {
		t.Errorf("2020s = %d, want 1", got["2020s"])
	}
}

func TestDescriptive_EmptyInput(t *testing.T) {
	// Every function must behave gracefully when called with an
	// empty slice: no panics, no NaN, no nil-map surprises.
	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "NumberFrequencies returns zero histograms",
			run: func(t *testing.T) {
				nums, stars := NumberFrequencies(nil)
				if nums != [50]int{} {
					t.Errorf("nums not zero: %v", nums)
				}
				if stars != [12]int{} {
					t.Errorf("stars not zero: %v", stars)
				}
			},
		},
		{
			name: "SumStatistics returns all zeros",
			run: func(t *testing.T) {
				mean, std, min, max := SumStatistics(nil)
				if mean != 0 || std != 0 || min != 0 || max != 0 {
					t.Errorf("got (%v,%v,%v,%v), want all zero", mean, std, min, max)
				}
				if math.IsNaN(mean) || math.IsNaN(std) {
					t.Errorf("NaN produced: mean=%v std=%v", mean, std)
				}
			},
		},
		{
			name: "ParityDistribution returns empty non-nil maps",
			run: func(t *testing.T) {
				odd, even := ParityDistribution(nil)
				if odd == nil || even == nil {
					t.Fatalf("maps must be non-nil: odd=%v even=%v", odd, even)
				}
				if len(odd) != 0 || len(even) != 0 {
					t.Errorf("expected empty maps, got odd=%v even=%v", odd, even)
				}
			},
		},
		{
			name: "DecadalDistribution returns empty map",
			run: func(t *testing.T) {
				got := DecadalDistribution(nil)
				if got == nil {
					t.Fatal("map must be non-nil")
				}
				if len(got) != 0 {
					t.Errorf("expected empty map, got %v", got)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestDescriptive_ParityDistribution_Mirror(t *testing.T) {
	// For any draw with k odd numbers, it must have 5-k even numbers,
	// so odd[k] == even[5-k] across the whole corpus. This catches
	// bookkeeping mistakes where the two maps drift out of sync.
	draws := []model.Draw{
		makeDraw(2024, 1, 5, [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}),
		makeDraw(2024, 1, 12, [5]int{2, 4, 6, 8, 10}, [2]int{1, 2}),
		makeDraw(2024, 1, 19, [5]int{1, 3, 5, 7, 9}, [2]int{1, 2}),
		makeDraw(2024, 1, 26, [5]int{11, 13, 15, 17, 19}, [2]int{1, 2}),
		makeDraw(2024, 2, 2, [5]int{22, 24, 26, 28, 30}, [2]int{1, 2}),
	}

	odd, even := ParityDistribution(draws)

	for k := 0; k <= model.NumNumbers; k++ {
		if odd[k] != even[model.NumNumbers-k] {
			t.Errorf("mirror violated at k=%d: odd[%d]=%d but even[%d]=%d",
				k, k, odd[k], model.NumNumbers-k, even[model.NumNumbers-k])
		}
	}

	// Totals across all buckets must equal the number of draws.
	var totalOdd, totalEven int
	for _, v := range odd {
		totalOdd += v
	}
	for _, v := range even {
		totalEven += v
	}
	if totalOdd != len(draws) || totalEven != len(draws) {
		t.Errorf("totals odd=%d even=%d, want %d each", totalOdd, totalEven, len(draws))
	}
}

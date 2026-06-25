package model

import (
	"strings"
	"testing"
	"time"
)

// validDraw returns a baseline valid Draw for use as a fixture in
// the table-driven tests below.
func validDraw() Draw {
	return Draw{
		Date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		N1:   1, N2: 12, N3: 23, N4: 34, N5: 45,
		S1:   3, S2: 9,
	}
}

func TestDraw_Validate_Valid(t *testing.T) {
	d := validDraw()
	if err := d.Validate(); err != nil {
		t.Fatalf("expected valid draw, got error: %v", err)
	}
}

func TestDraw_Validate_EdgeValues(t *testing.T) {
	cases := []struct {
		name string
		nums [5]int
		stars [2]int
	}{
		{"all min", [5]int{1, 2, 3, 4, 5}, [2]int{1, 2}},
		{"all max numbers", [5]int{46, 47, 48, 49, 50}, [2]int{11, 12}},
		{"all max stars", [5]int{10, 20, 30, 40, 50}, [2]int{12, 12+1-1}}, // 12, 12 fails
	}
	// Replace last case to actually test max stars distinctly
	cases[2].stars = [2]int{11, 12}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := Draw{
				Date: time.Now(),
				N1: tc.nums[0], N2: tc.nums[1], N3: tc.nums[2], N4: tc.nums[3], N5: tc.nums[4],
				S1: tc.stars[0], S2: tc.stars[1],
			}
			if err := d.Validate(); err != nil {
				t.Fatalf("expected valid, got %v", err)
			}
		})
	}
}

func TestDraw_Validate_Invalid(t *testing.T) {
	base := validDraw()
	cases := []struct {
		name    string
		mutate  func(*Draw)
		wantSub string // substring expected in the error
	}{
		{
			name:    "zero date",
			mutate:  func(d *Draw) { d.Date = time.Time{} },
			wantSub: "date is zero",
		},
		{
			name:    "number too low",
			mutate:  func(d *Draw) { d.N1 = 0 },
			wantSub: "out of range",
		},
		{
			name:    "number too high",
			mutate:  func(d *Draw) { d.N5 = 51 },
			wantSub: "out of range",
		},
		{
			name:    "duplicate number",
			mutate:  func(d *Draw) { d.N2 = d.N1 },
			wantSub: "duplicate number",
		},
		{
			name:    "star too low",
			mutate:  func(d *Draw) { d.S1 = 0 },
			wantSub: "out of range",
		},
		{
			name:    "star too high",
			mutate:  func(d *Draw) { d.S2 = 13 },
			wantSub: "out of range",
		},
		{
			name:    "duplicate star",
			mutate:  func(d *Draw) { d.S2 = d.S1 },
			wantSub: "duplicate star",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := base
			tc.mutate(&d)
			err := d.Validate()
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error %q does not contain %q", err.Error(), tc.wantSub)
			}
		})
	}
}

func TestDraw_String(t *testing.T) {
	d := validDraw()
	got := d.String()
	want := "2024-01-05 1,12,23,34,45  3,9"
	if got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestDraw_Normalize(t *testing.T) {
	d := Draw{
		Date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		N1:   45, N2: 1, N3: 34, N4: 12, N5: 23,
		S1:   9, S2: 3,
	}
	got := d.Normalize()
	want := Draw{
		Date: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		N1:   1, N2: 12, N3: 23, N4: 34, N5: 45,
		S1:   3, S2: 9,
	}
	if got != want {
		t.Fatalf("Normalize() = %+v, want %+v", got, want)
	}
	// Original should not be modified.
	if d.N1 != 45 {
		t.Fatalf("Normalize mutated original: %+v", d)
	}
}

func TestDraw_NumbersAndStars(t *testing.T) {
	d := validDraw()
	if got := d.Numbers(); len(got) != 5 ||
		got[0] != d.N1 || got[1] != d.N2 || got[2] != d.N3 || got[3] != d.N4 || got[4] != d.N5 {
		t.Fatalf("Numbers() = %v", got)
	}
	if got := d.Stars(); len(got) != 2 || got[0] != d.S1 || got[1] != d.S2 {
		t.Fatalf("Stars() = %v", got)
	}
}

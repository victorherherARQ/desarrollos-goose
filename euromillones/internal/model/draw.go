// Package model defines the core domain types for the Euromillones analyzer.
package model

import (
	"fmt"
	"sort"
	"time"
)

// Valid ranges for a Euromillones draw.
//
// In the official game 5 numbers are drawn from 1..50 and 2 "stars"
// from 1..12.
const (
	MinNumber  = 1
	MaxNumber  = 50
	MinStar    = 1
	MaxStar    = 12
	NumNumbers = 5
	NumStars   = 2
)

// Draw represents a single Euromillones draw.
//
// The five numbers (N1..N5) and the two stars (S1, S2) are stored
// sorted in ascending order so that equality between Draws is
// independent of the original extraction order.
type Draw struct {
	Date time.Time
	N1   int
	N2   int
	N3   int
	N4   int
	N5   int
	S1   int
	S2   int
}

// Numbers returns the five main numbers as a slice.
func (d Draw) Numbers() []int {
	return []int{d.N1, d.N2, d.N3, d.N4, d.N5}
}

// Stars returns the two stars as a slice.
func (d Draw) Stars() []int {
	return []int{d.S1, d.S2}
}

// Validate checks that all fields are within their legal ranges and
// that the numbers/stars are distinct.
//
// It returns nil when the Draw is valid, otherwise a descriptive
// error wrapped with %w so callers can inspect it with errors.Is.
func (d Draw) Validate() error {
	if d.Date.IsZero() {
		return fmt.Errorf("validate draw: date is zero")
	}
	if err := validateNumbers(d.Numbers()); err != nil {
		return fmt.Errorf("validate draw: %w", err)
	}
	if err := validateStars(d.Stars()); err != nil {
		return fmt.Errorf("validate draw: %w", err)
	}
	return nil
}

// validateNumbers checks that every value is within [MinNumber, MaxNumber]
// and that all five numbers are distinct.
func validateNumbers(nums []int) error {
	if len(nums) != NumNumbers {
		return fmt.Errorf("expected %d numbers, got %d", NumNumbers, len(nums))
	}
	seen := make(map[int]struct{}, len(nums))
	for i, n := range nums {
		if n < MinNumber || n > MaxNumber {
			return fmt.Errorf("number N%d=%d out of range [%d,%d]", i+1, n, MinNumber, MaxNumber)
		}
		if _, dup := seen[n]; dup {
			return fmt.Errorf("duplicate number %d", n)
		}
		seen[n] = struct{}{}
	}
	return nil
}

// validateStars checks that every star is within [MinStar, MaxStar]
// and that both stars are distinct.
func validateStars(stars []int) error {
	if len(stars) != NumStars {
		return fmt.Errorf("expected %d stars, got %d", NumStars, len(stars))
	}
	for i, s := range stars {
		if s < MinStar || s > MaxStar {
			return fmt.Errorf("star S%d=%d out of range [%d,%d]", i+1, s, MinStar, MaxStar)
		}
	}
	if stars[0] == stars[1] {
		return fmt.Errorf("duplicate star %d", stars[0])
	}
	return nil
}

// String returns a human-readable representation of the Draw.
//
// Format: YYYY-MM-DD N1,N2,N3,N4,N5  S1,S2
func (d Draw) String() string {
	return fmt.Sprintf("%s %d,%d,%d,%d,%d  %d,%d",
		d.Date.Format("2006-01-02"),
		d.N1, d.N2, d.N3, d.N4, d.N5,
		d.S1, d.S2)
}

// Normalize returns a copy of the Draw with the numbers and stars
// sorted in ascending order.
//
// The original Draw is not modified.
func (d Draw) Normalize() Draw {
	c := d
	nums := []int{c.N1, c.N2, c.N3, c.N4, c.N5}
	sort.Ints(nums)
	c.N1, c.N2, c.N3, c.N4, c.N5 = nums[0], nums[1], nums[2], nums[3], nums[4]

	stars := []int{c.S1, c.S2}
	sort.Ints(stars)
	c.S1, c.S2 = stars[0], stars[1]
	return c
}

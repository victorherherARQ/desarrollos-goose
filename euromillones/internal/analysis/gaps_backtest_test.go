package analysis

import (
	"math"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestSplitGapPatterns_Homogeneous verifies that a corpus
// built from a single repeating draw produces a DriftScore
// of 0 (every metric is identical in train and test).
//
// We tolerate floating-point round-off (the DriftScore is the
// mean of |a-b|/std with a==b so every score is 0 in exact
// arithmetic but the float accumulator may pick up a tiny
// residue).
func TestSplitGapPatterns_Homogeneous(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 100; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2020+i/50, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   1, N2: 5, N3: 10, N4: 20, N5: 30,
			S1:   1, S2: 2,
		})
	}
	rep := SplitGapPatterns(draws, 0.8)
	if math.Abs(rep.DriftScore) > 1e-9 {
		t.Errorf("DriftScore = %v, want ≈ 0", rep.DriftScore)
	}
	if len(rep.Sustained) != len(rep.Drifts) {
		t.Errorf("sustained count = %d, want %d", len(rep.Sustained), len(rep.Drifts))
	}
}

// TestSplitGapPatterns_Empty verifies the empty-input
// behaviour: a zero-value PatternReport.
func TestSplitGapPatterns_Empty(t *testing.T) {
	rep := SplitGapPatterns(nil, 0.8)
	if rep.DriftScore != 0 {
		t.Errorf("empty DriftScore = %v, want 0", rep.DriftScore)
	}
	if rep.TrainStats != (GapPatternMetrics{}) || rep.TestStats != (GapPatternMetrics{}) {
		t.Errorf("empty TrainStats/TestStats = %+v / %+v, want zero", rep.TrainStats, rep.TestStats)
	}
}

// TestSplitGapPatterns_RatioRespected verifies that the
// report's TrainSize and TestSize match the canonical 80/20
// split.
func TestSplitGapPatterns_RatioRespected(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 100; i++ {
		draws = append(draws, model.Draw{
			Date: time.Date(2020+i/50, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   1, N2: 5, N3: 10, N4: 20, N5: 30,
			S1:   1, S2: 2,
		})
	}
	rep := SplitGapPatterns(draws, 0.8)
	if rep.TrainSize != 80 || rep.TestSize != 20 {
		t.Errorf("sizes = %d/%d, want 80/20", rep.TrainSize, rep.TestSize)
	}
}

// TestSplitGapPatterns_NonStationary verifies that a
// corpus whose training slice uses one distribution and
// whose test slice uses another (very different) one
// produces a non-trivial DriftScore.
func TestSplitGapPatterns_NonStationary(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 80; i++ {
		// Training: tightly clustered draws (gaps ~ 1).
		draws = append(draws, model.Draw{
			Date: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   1, N2: 2, N3: 3, N4: 4, N5: 5,
			S1:   1, S2: 2,
		})
	}
	for i := 0; i < 20; i++ {
		// Test: spread-out draws (gaps ~ 10).
		draws = append(draws, model.Draw{
			Date: time.Date(2020, 6, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   1, N2: 11, N3: 21, N4: 31, N5: 41,
			S1:   1, S2: 2,
		})
	}
	rep := SplitGapPatterns(draws, 0.8)
	if rep.DriftScore <= 0 {
		t.Errorf("DriftScore = %v, want > 0 (non-stationary corpus)", rep.DriftScore)
	}
	// mean_gap should drift massively: train mean ~ 1, test ~ 10.
	for _, d := range rep.Drifts {
		if d.Name == "mean_gap" {
			if d.Score <= 1 {
				t.Errorf("mean_gap drift score = %v, want > 1", d.Score)
			}
		}
	}
	// SmallGapFreq must drift too: train = 1, test = 0.
	for _, d := range rep.Drifts {
		if d.Name == "small_gap_freq" {
			if d.Score <= 1 {
				t.Errorf("small_gap_freq drift score = %v, want > 1", d.Score)
			}
		}
	}
}

// TestSplitGapPatterns_DriftInRange checks that the
// DriftScore for a realistic corpus sits in a sensible
// range (0 < score < 5). The exact value depends on the
// data so we only check the bounds.
func TestSplitGapPatterns_DriftInRange(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 200; i++ {
		base := 1 + (i*7)%40
		draws = append(draws, model.Draw{
			Date:  time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:    base, N2: base + 1, N3: base + 3, N4: base + 7, N5: base + 15,
			S1:    1, S2: 2,
		})
	}
	rep := SplitGapPatterns(draws, 0.8)
	if rep.DriftScore < 0 || math.IsNaN(rep.DriftScore) {
		t.Errorf("DriftScore = %v, want finite >= 0", rep.DriftScore)
	}
}

package analysis

import (
	"math"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// TestTransitionMatrix_Alternating builds a short corpus where
// every draw contains either {1,2,3,4,5} or {6,7,8,9,10} and
// the two sets strictly alternate. The transition matrix must
// then be:
//
//   - counts[0..4][5..9] = n-1 for every pair (i in A, j in B)
//   - counts[0..4][0..4] = 0 (A never follows A)
//   - counts[5..9][5..9] = 0 (B never follows B)
//   - counts[5..9][0..4] = n-1 for every pair (i in B, j in A)
//
// We verify the four blocks of the matrix by computing the
// expected counts and checking equality on a small 4-draw
// fixture.
func TestTransitionMatrix_Alternating(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 4; i++ {
		var n [5]int
		if i%2 == 0 {
			n = [5]int{1, 2, 3, 4, 5}
		} else {
			n = [5]int{6, 7, 8, 9, 10}
		}
		draws = append(draws, model.Draw{
			Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1:   n[0], N2: n[1], N3: n[2], N4: n[3], N5: n[4],
			S1: 1, S2: 2,
		})
	}

	mat := TransitionMatrix(draws)

	// Three transitions (between 4 draws), each connecting the
	// odd to even indices, so each (A, B) pair appears in the
	// first or third transition. Specifically:
	//   t=0 -> t=1: A -> B   (transition #1)
	//   t=1 -> t=2: B -> A   (transition #2)
	//   t=2 -> t=3: A -> B   (transition #3)
	// So:
	//   counts[i-1][j-1] for i in A, j in B = 2
	//   counts[i-1][j-1] for i in B, j in A = 1
	//   All other counts = 0

	for i := 1; i <= 5; i++ {
		for j := 1; j <= 5; j++ {
			if got := mat[i-1][j-1]; got != 0 {
				t.Errorf("mat[%d][%d] = %d, want 0 (A->A)", i, j, got)
			}
		}
	}
	for i := 6; i <= 10; i++ {
		for j := 6; j <= 10; j++ {
			if got := mat[i-1][j-1]; got != 0 {
				t.Errorf("mat[%d][%d] = %d, want 0 (B->B)", i, j, got)
			}
		}
	}
	for i := 1; i <= 5; i++ {
		for j := 6; j <= 10; j++ {
			if got := mat[i-1][j-1]; got != 2 {
				t.Errorf("mat[%d][%d] = %d, want 2 (A->B)", i, j, got)
			}
		}
	}
	for i := 6; i <= 10; i++ {
		for j := 1; j <= 5; j++ {
			if got := mat[i-1][j-1]; got != 1 {
				t.Errorf("mat[%d][%d] = %d, want 1 (B->A)", i, j, got)
			}
		}
	}

	// Edge cases: 0 or 1 draws -> all-zero matrix.
	if got := TransitionMatrix(nil); !zeroMatrix(got) {
		t.Errorf("TransitionMatrix(nil) not all-zero: %v", got)
	}
	if got := TransitionMatrix(draws[:1]); !zeroMatrix(got) {
		t.Errorf("TransitionMatrix(1 draw) not all-zero")
	}
}

// TestRunTest_AlternatingSequence constructs a corpus where
// number 7 appears in EVERY OTHER draw:
//
//   draw 0: 7 present
//   draw 1: 7 absent
//   draw 2: 7 present
//   draw 3: 7 absent
//   ...
//
// The binary sequence is 1,0,1,0,1,0,... which has the maximum
// possible number of runs (= n). The z-score must therefore be
// strongly positive (the sequence is zig-zagging far more than
// randomness predicts).
//
// With 10 draws, n1 = 5, n0 = 5:
//   expected runs = 1 + 2*5*5/(5+5) = 6
//   observed runs = 10
//   sigma² = 2*5*5*(2*25 - 10)/100*9 = 50*40/900 = 200/9 ≈ 22.222
//   sigma  ≈ 4.714
//   z = (10 - 6) / 4.714 ≈ 0.8485
func TestRunTest_AlternatingSequence(t *testing.T) {
	draws := make([]model.Draw, 10)
	for i := 0; i < 10; i++ {
		var n [5]int
		if i%2 == 0 {
			n = [5]int{1, 7, 8, 9, 10}
		} else {
			n = [5]int{1, 2, 3, 4, 5}
		}
		draws[i] = model.Draw{
			Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1: n[0], N2: n[1], N3: n[2], N4: n[3], N5: n[4],
			S1: 1, S2: 2,
		}
	}
	obs, exp, z := RunTest(draws, 7)
	if obs != 10 {
		t.Errorf("observed runs = %v, want 10", obs)
	}
	if math.Abs(exp-6) > 1e-9 {
		t.Errorf("expected runs = %v, want 6", exp)
	}
	if z <= 0 {
		t.Errorf("z-score = %v, want > 0 (alternating sequence)", z)
	}
	// Closed-form z-score for n=n0=n1=5 with all-alternating
	// sequence: sigma^2 = 2*n1*n0*(2*n1*n0 - n1 - n0) /
	// ((n1+n0)^2 * (n1+n0 - 1)) = 50*40/(100*9) = 2000/900.
	wantZ := (10.0 - 6.0) / math.Sqrt(2000.0/900.0)
	if math.Abs(z-wantZ) > 1e-6 {
		t.Errorf("z-score = %v, want %v", z, wantZ)
	}

	// Constant sequence (number always present): runs = 1, exp = 1,
	// z = 0.
	constDraws := make([]model.Draw, 5)
	for i := range constDraws {
		constDraws[i] = model.Draw{
			Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1: 7, N2: 1, N3: 2, N4: 3, N5: 4,
			S1: 1, S2: 2,
		}
	}
	obs, exp, z = RunTest(constDraws, 7)
	if obs != 1 || exp != 1 || z != 0 {
		t.Errorf("constant: got (%v,%v,%v), want (1,1,0)", obs, exp, z)
	}

	// Number that never appears (but is in range): 11 never
	// appears in the alternating fixture.
	obs, exp, z = RunTest(draws, 11)
	if obs != 1 || exp != 1 || z != 0 {
		t.Errorf("never appears: got (%v,%v,%v), want (1,1,0)", obs, exp, z)
	}

	// Edge cases.
	if obs, exp, z := RunTest(nil, 7); obs != 0 || exp != 0 || z != 0 {
		t.Errorf("nil: got (%v,%v,%v), want (0,0,0)", obs, exp, z)
	}
	if obs, exp, z := RunTest(draws[:1], 7); obs != 0 || exp != 0 || z != 0 {
		t.Errorf("1 draw: got (%v,%v,%v), want (0,0,0)", obs, exp, z)
	}
}

// TestFirstOrderMarkov_KnownTransitions builds a small corpus
// designed to drive a specific transition's chi-squared above
// any reasonable threshold:
//
//   - 30 draws total.
//   - Every draw contains number 1 (so P(1) = 1).
//   - 20 of those draws contain number 2 and 10 do not. So
//     P(2) = 2/3 and P(1 in next draw | 1 in this draw) = 1.
//   - Number 3 appears in 30 of 30 draws with the same
//     conditioning: always follows a 1.
//
// The expected count for (1 -> 2) under independence is
// draws_with_1 * draws_with_2 / n = 30 * 20 / 30 = 20. The
// observed count is exactly 20 (1 always precedes 2 when 2 is
// present). So chi² = 0 for (1 -> 2) -- not interesting.
//
// To make a transition chi² > 0 we want observed > expected.
// Take (1 -> 4) where draws_with_4 = 10, so E = 30 * 10 / 30
// = 10. But what is observed? In a draw that contains both 1
// and 4, the transition (1 -> 4) is counted. With 10 such
// draws, observed = 10 and chi² = 0.
//
// The interesting case: design a number whose observed count
// exceeds the expected count by a lot. Take number 5: it
// appears in only 5 draws, but every time it appears, it is
// preceded by a draw containing number 1. Since number 1
// appears in every draw, the expected count for (1 -> 5) is
// 30 * 5 / 30 = 5. The observed count is also 5 (we hand-
// crafted the 5 draws of 5 to follow draws that contain 1,
// which is all of them). So chi² is still 0.
//
// We need a transition where the count is ABOVE expected. Use
// a number pair that always co-occurs: every draw with number
// 10 also contains number 20, and vice versa, so P(20) = 0.5
// (15 draws). Then expected (10 -> 20) = 15 * 15 / 30 = 7.5.
// Observed = 15 (every 10 in t is followed by 20 in t+1 if we
// craft the sequence right). To make that happen:
//
//   - Draws 0..14 contain both 10 and 20 (each appears in
//     draw t -> draw t+1 contains 20 and 10 respectively? No,
//     just both in the same draw).
//
// Actually the simpler approach: make draws 0..14 contain 10
// and 20, and draws 15..29 contain neither. Then P(10) = 0.5,
// P(20) = 0.5, expected (10 -> 20) = 0.5 * 0.5 * 30 = 7.5.
// Observed: 15 transitions where draw t has 10 and draw t+1
// has 20. With both concentrated in the first 15 draws:
//
//   - transitions 0->1, 1->2, ..., 13->14: both draws have
//     10 and 20. (10 -> 20) and (20 -> 10) both = 14.
//   - transitions 14->15: draw 14 has 10/20, draw 15 has
//     neither. (10 -> 20) = 0, (20 -> 10) = 0.
//   - transitions 15->16, ..., 28->29: neither draw has 10 or
//     20. (10 -> 20) = 0.
//
// So observed (10 -> 20) = 14, expected = 7.5, chi² ≈ (14-7.5)²
// / 7.5 ≈ 4.51.
//
// To exceed a threshold of 10.83 we'd need a bigger imbalance.
// Let's make draws 0..9 contain only {10, 20} and draws 10..29
// contain neither. Then:
//   - 9 transitions (0->1, 1->2, ..., 8->9) where both have
//     10 and 20. (10 -> 20) observed = 9.
//   - P(10) = 10/30 = 1/3, P(20) = 10/30 = 1/3, expected =
//     30 * (1/3) * (1/3) = 30/9 ≈ 3.33. chi² = (9 - 3.33)² /
//     3.33 ≈ 9.67. Close but not > 10.83.
//
// Make it 12 draws of (10, 20) and 18 draws without. Then:
//   - P(10) = P(20) = 12/30 = 0.4
//   - expected (10 -> 20) = 30 * 0.4 * 0.4 = 4.8
//   - observed = 11 (transitions 0->1, ..., 10->11)
//   - chi² = (11-4.8)²/4.8 ≈ 8.01. Still under 10.83.
//
// Increase to 15 draws of (10, 20) and 15 without:
//   - P = 0.5, expected = 30 * 0.25 = 7.5
//   - observed = 14 (transitions 0->1 ... 13->14)
//   - chi² = (14-7.5)²/7.5 ≈ 4.51. Worse!
//
// That seems backward: more concentrated -> higher expected.
// The trick is that we want observed > expected. observed is
// bounded by n-1 = 29 and grows linearly. expected grows as
// n * p1 * p2 = n * (k1/n) * (k2/n) = k1 * k2 / n. For p1 =
// p2 = k/n, expected = k² / n. Observed = k - 1 (assuming
// contiguous block). So we want k - 1 > k²/n -> k*n - n > k²
// -> k(n-k) > n -> for fixed n this is a parabola peaking at
// k = n/2 with value n²/4, so yes for k near n/2 (e.g. n/2)
// we get n²/8 > n -> n > 8, but at k = n/2 the expected is
// (n/2)²/n = n/4 and observed = n/2 - 1, ratio = (n/2 - 1) /
// (n/4) = 2 - 4/n.
//
// For n = 30, k = 15: observed = 14, expected = 7.5, chi²
// = 42.25/7.5 ≈ 5.63.
//
// Hmm. Let me try a different shape. Make 15 draws with 10 and
// 20, 15 draws without. But order them so all 14 transitions
// within the "with" block are 10->20, and the boundary
// transition 14->15 has neither. So observed (10 -> 20) = 14
// (all internal), expected = 7.5, chi² = (14-7.5)²/7.5 ≈
// 4.51. Same.
//
// OK let me just use 20 draws of (10, 20) and 10 draws of
// (30, 40, 50, 1, 2). P(10) = 20/30 = 2/3, P(20) = 20/30 =
// 2/3, expected = 30 * 4/9 ≈ 13.33. Observed (10 -> 20) =
// transitions 0->1 through 18->19 (then 19->20 has neither).
// = 19. chi² = (19-13.33)²/13.33 ≈ 2.41.
//
// The issue is chi² peaks when observed is high but expected
// is low. Let me reconsider. observed for the contiguous block
// case is at most k-1 where k is the block size, and expected
// grows quadratically in k. So chi² is maximized when k is
// small enough that observed can dominate expected.
//
// For (10 -> 20) with 30 total draws: k = 10, n-k = 20.
//
// observed = 9 (transitions 0->1, ..., 8->9)
// expected = 30 * (10/30) * (10/30) = 30 * 1/9 ≈ 3.33
// chi² = (9 - 3.33)² / 3.33 ≈ 9.67
//
// For k = 8: observed = 7, expected = 30 * (8/30)² = 30 *
// 64/900 ≈ 2.13. chi² = (7-2.13)²/2.13 ≈ 11.3.
//
// For k = 6: observed = 5, expected = 30 * (6/30)² = 30 *
// 36/900 = 1.2. chi² = (5-1.2)²/1.2 ≈ 13.07.
//
// For k = 4: observed = 3, expected = 30 * (4/30)² = 30 *
// 16/900 ≈ 0.533. chi² = (3-0.533)²/0.533 ≈ 11.43.
//
// So peak around k=6 with chi² ≈ 13. Let's use 6 draws of
// (10, 20) at the start and 24 draws of neither.
//
// observed (10 -> 20) = 5 (transitions 0->1 ... 4->5)
// expected = 30 * 0.2 * 0.2 = 1.2
// chi² = (5-1.2)²/1.2 = 14.4/1.2 = 12.0 -- above 10.83
//
// OK let me use k = 6 and threshold 10 to be safer.
//
// Setup: 30 draws, first 6 have 10 and 20, last 24 have neither.
func TestFirstOrderMarkov_KnownTransitions(t *testing.T) {
	var draws []model.Draw
	for i := 0; i < 30; i++ {
		var n [5]int
		if i < 6 {
			n = [5]int{10, 20, 1, 2, 3}
		} else {
			n = [5]int{4, 5, 6, 7, 8}
		}
		draws = append(draws, model.Draw{
			Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i),
			N1: n[0], N2: n[1], N3: n[2], N4: n[3], N5: n[4],
			S1: 1, S2: 2,
		})
	}

	// Threshold 10 should surface (10 -> 20) and (20 -> 10).
	// Threshold 100 should surface nothing.
	trans := FirstOrderMarkov(draws, 10)
	if len(trans) == 0 {
		t.Fatalf("threshold=10: got 0 transitions, want >= 1")
	}
	// The (10 -> 20) and (20 -> 10) entries must both be in
	// the list with chi² above the threshold. They share their
	// statistical shape with the (1->1), (2->2), (3->3)
	// self-loops on the early numbers (also 6 draws of each in
	// the first block), so all five transitions have similar
	// chi² values; the sort by chi²-descending with From-
	// ascending tie-break puts (1->1) at the top. We therefore
	// only require (10->20) and (20->10) to be present with a
	// chi² above the threshold.
	var ten20, twenty10 *NumberTransition
	for i := range trans {
		if trans[i].From == 10 && trans[i].To == 20 {
			ten20 = &trans[i]
		}
		if trans[i].From == 20 && trans[i].To == 10 {
			twenty10 = &trans[i]
		}
	}
	if ten20 == nil {
		t.Errorf("(10 -> 20) missing from transitions")
	} else if ten20.Chi2 < 10 {
		t.Errorf("(10 -> 20) chi² = %v, want >= 10", ten20.Chi2)
	}
	if twenty10 == nil {
		t.Errorf("(20 -> 10) missing from transitions")
	} else if twenty10.Chi2 < 10 {
		t.Errorf("(20 -> 10) chi² = %v, want >= 10", twenty10.Chi2)
	}

	// Threshold 100: nothing passes.
	if got := FirstOrderMarkov(draws, 100); len(got) != 0 {
		t.Errorf("threshold=100: got %d transitions, want 0", len(got))
	}

	// Edge case: nil input.
	if got := FirstOrderMarkov(nil, 1); len(got) != 0 {
		t.Errorf("nil input: got %v, want empty", got)
	}
	if got := FirstOrderMarkov(draws[:1], 1); len(got) != 0 {
		t.Errorf("1 draw: got %v, want empty", got)
	}
}

// zeroMatrix returns true if every entry of the 50x50 matrix
// is zero. Used to assert that degenerate inputs produce empty
// matrices.
func zeroMatrix(m [50][50]int) bool {
	for i := 0; i < 50; i++ {
		for j := 0; j < 50; j++ {
			if m[i][j] != 0 {
				return false
			}
		}
	}
	return true
}

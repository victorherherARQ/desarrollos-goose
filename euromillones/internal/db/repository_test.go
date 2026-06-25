package db

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// tmpDB returns a Repository backed by a temporary file. The test
// is responsible for calling Close().
func tmpDB(t *testing.T) *Repository {
	t.Helper()
	dir := t.TempDir()
	repo, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })
	return repo
}

func sampleDraw(year int, month time.Month, day int, n1, n2, n3, n4, n5, s1, s2 int) model.Draw {
	return model.Draw{
		Date: time.Date(year, month, day, 0, 0, 0, 0, time.UTC),
		N1:   n1, N2: n2, N3: n3, N4: n4, N5: n5,
		S1:   s1, S2: s2,
	}
}

func TestRepository_OpenCreatesSchema(t *testing.T) {
	repo := tmpDB(t)
	// After opening, the draws table must exist. COUNT should work.
	if n, err := repo.Count(); err != nil {
		t.Fatalf("Count after open: %v", err)
	} else if n != 0 {
		t.Fatalf("Count after open = %d, want 0", n)
	}
}

func TestRepository_InsertAndCount(t *testing.T) {
	repo := tmpDB(t)
	draws := []model.Draw{
		sampleDraw(2024, 1, 5, 1, 12, 23, 34, 45, 3, 9),
		sampleDraw(2024, 1, 12, 2, 11, 22, 33, 44, 1, 5),
	}
	n, err := repo.Insert(draws)
	if err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if n != 2 {
		t.Fatalf("Inserted = %d, want 2", n)
	}
	c, err := repo.Count()
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if c != 2 {
		t.Fatalf("Count = %d, want 2", c)
	}
}

func TestRepository_InsertIdempotent(t *testing.T) {
	repo := tmpDB(t)
	d := sampleDraw(2024, 1, 5, 1, 12, 23, 34, 45, 3, 9)
	if _, err := repo.Insert([]model.Draw{d}); err != nil {
		t.Fatalf("first insert: %v", err)
	}
	// Second insert with the same date should be a no-op.
	n, err := repo.Insert([]model.Draw{d})
	if err != nil {
		t.Fatalf("second insert: %v", err)
	}
	if n != 0 {
		t.Fatalf("second insert inserted %d, want 0", n)
	}
	if c, _ := repo.Count(); c != 1 {
		t.Fatalf("Count after dup insert = %d, want 1", c)
	}
}

func TestRepository_InsertRejectsInvalidDraw(t *testing.T) {
	repo := tmpDB(t)
	bad := sampleDraw(2024, 1, 5, 0, 12, 23, 34, 45, 3, 9) // N1=0 out of range
	if _, err := repo.Insert([]model.Draw{bad}); err == nil {
		t.Fatalf("expected error for invalid draw, got nil")
	}
}

func TestRepository_GetAll(t *testing.T) {
	repo := tmpDB(t)
	in := []model.Draw{
		sampleDraw(2024, 1, 12, 2, 11, 22, 33, 44, 1, 5),
		sampleDraw(2024, 1, 5, 1, 12, 23, 34, 45, 3, 9),
		sampleDraw(2024, 1, 9, 5, 10, 20, 30, 40, 2, 7),
	}
	if _, err := repo.Insert(in); err != nil {
		t.Fatalf("Insert: %v", err)
	}

	out, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("len = %d, want 3", len(out))
	}
	// Must be sorted ascending by date.
	for i := 1; i < len(out); i++ {
		if out[i].Date.Before(out[i-1].Date) {
			t.Fatalf("GetAll not sorted: %v", out)
		}
	}
	// The three input dates are Jan 5, Jan 9 and Jan 12. The row
	// with the earliest date has N1=1, the latest has N1=2.
	if out[0].N1 != 1 || out[0].Date.Day() != 5 {
		t.Fatalf("first draw = %+v, want date=2024-01-05 N1=1", out[0])
	}
	if out[2].N1 != 2 || out[2].Date.Day() != 12 {
		t.Fatalf("last draw = %+v, want date=2024-01-12 N1=2", out[2])
	}
}

func TestRepository_EmptyGetAll(t *testing.T) {
	repo := tmpDB(t)
	got, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty slice, got %d", len(got))
	}
}

func TestRepository_InsertEmptySlice(t *testing.T) {
	repo := tmpDB(t)
	n, err := repo.Insert(nil)
	if err != nil {
		t.Fatalf("Insert(nil): %v", err)
	}
	if n != 0 {
		t.Fatalf("Insert(nil) returned %d, want 0", n)
	}
}

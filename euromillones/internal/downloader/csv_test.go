package downloader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

func writeTempCSV(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "test.csv")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatalf("write csv: %v", err)
	}
	return p
}

func TestLoadCSV_Basic(t *testing.T) {
	body := strings.Join([]string{
		"date,n1,n2,n3,n4,n5,s1,s2",
		"2024-01-05,1,12,23,34,45,3,9",
		"2024-01-12,2,11,22,33,44,1,5",
		"",
	}, "\n")
	draws, err := LoadCSV(writeTempCSV(t, body))
	if err != nil {
		t.Fatalf("LoadCSV: %v", err)
	}
	if len(draws) != 2 {
		t.Fatalf("len = %d, want 2", len(draws))
	}
	if draws[0].Date.Format("2006-01-02") != "2024-01-05" {
		t.Fatalf("date[0] = %v", draws[0].Date)
	}
	if draws[1].N5 != 44 || draws[1].S1 != 1 {
		t.Fatalf("draw[1] = %+v", draws[1])
	}
}

func TestLoadCSV_HeaderIsSkipped(t *testing.T) {
	// LoadCSV always consumes the first row as the header. A
	// file with no real header line therefore yields no draws.
	body := "2024-01-05,1,12,23,34,45,3,9\n"
	draws, err := LoadCSV(writeTempCSV(t, body))
	if err != nil {
		t.Fatalf("LoadCSV: %v", err)
	}
	if len(draws) != 0 {
		t.Fatalf("len = %d, want 0 (first row treated as header)", len(draws))
	}
}

func TestLoadCSV_MissingFile(t *testing.T) {
	if _, err := LoadCSV("/no/such/path/does-not-exist.csv"); err == nil {
		t.Fatalf("expected error for missing file")
	}
}

func TestLoadCSV_InvalidDate(t *testing.T) {
	body := "date,n1,n2,n3,n4,n5,s1,s2\nnot-a-date,1,2,3,4,5,1,2\n"
	if _, err := LoadCSV(writeTempCSV(t, body)); err == nil {
		t.Fatalf("expected error for invalid date")
	} else if !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("error %q should reference line 2", err)
	}
}

func TestLoadCSV_OutOfRangeNumber(t *testing.T) {
	body := "date,n1,n2,n3,n4,n5,s1,s2\n2024-01-05,1,2,3,4,99,1,2\n"
	if _, err := LoadCSV(writeTempCSV(t, body)); err == nil {
		t.Fatalf("expected validation error for number 99")
	} else if !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("error %q should mention out of range", err)
	}
}

func TestLoadCSV_Normalization(t *testing.T) {
	body := "date,n1,n2,n3,n4,n5,s1,s2\n2024-01-05,45,1,34,12,23,9,3\n"
	draws, err := LoadCSV(writeTempCSV(t, body))
	if err != nil {
		t.Fatalf("LoadCSV: %v", err)
	}
	if len(draws) != 1 {
		t.Fatalf("len = %d", len(draws))
	}
	d := draws[0]
	if d.N1 != 1 || d.N5 != 45 || d.S1 != 3 || d.S2 != 9 {
		t.Fatalf("rows not normalized: %+v", d)
	}
}

func TestLoadCSV_RealFixture(t *testing.T) {
	// Exercise the parser with a fixture that mirrors the real
	// data/results.csv layout, but contains two rows only.
	body := strings.Join([]string{
		"date,n1,n2,n3,n4,n5,s1,s2",
		"2004-02-13,16,29,32,36,41,7,9",
		"2004-02-20,7,13,39,47,50,2,5",
	}, "\n")
	draws, err := LoadCSV(writeTempCSV(t, body))
	if err != nil {
		t.Fatalf("LoadCSV: %v", err)
	}
	want := []model.Draw{
		{Date: time.Date(2004, 2, 13, 0, 0, 0, 0, time.UTC),
			N1: 16, N2: 29, N3: 32, N4: 36, N5: 41, S1: 7, S2: 9},
		{Date: time.Date(2004, 2, 20, 0, 0, 0, 0, time.UTC),
			N1: 7, N2: 13, N3: 39, N4: 47, N5: 50, S1: 2, S2: 5},
	}
	if len(draws) != len(want) {
		t.Fatalf("len = %d, want %d", len(draws), len(want))
	}
	for i := range want {
		if draws[i].Date != want[i].Date ||
			draws[i].N1 != want[i].N1 || draws[i].N5 != want[i].N5 ||
			draws[i].S1 != want[i].S1 || draws[i].S2 != want[i].S2 {
			t.Fatalf("draw[%d] = %+v, want %+v", i, draws[i], want[i])
		}
	}
}

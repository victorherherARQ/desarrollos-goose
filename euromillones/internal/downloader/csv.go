// Package downloader loads historical Euromillones draws from CSV
// sources. The HTTP/scraping pieces will be added in a later phase;
// for now only the CSV parser is implemented.
package downloader

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/vhdez/euromillones/internal/model"
)

// LoadCSV parses the CSV file at path and returns the draws it
// contains. The expected layout is:
//
//	date,n1,n2,n3,n4,n5,s1,s2
//	2004-02-13,16,29,32,36,41,7,9
//
// Both the header row and trailing blank rows are tolerated. Any
// row that fails to parse or to validate is reported as an error
// wrapped with the line number so the caller can pinpoint it.
func LoadCSV(path string) ([]model.Draw, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv %q: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = 8
	r.TrimLeadingSpace = true

	// Optional header
	if _, err := r.Read(); err != nil && err != io.EOF {
		return nil, fmt.Errorf("read header: %w", err)
	}

	var draws []model.Draw
	line := 1 // header consumed
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("read line %d: %w", line, err)
		}
		d, err := parseRow(rec)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if err := d.Validate(); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		draws = append(draws, d)
	}
	return draws, nil
}

// parseRow converts one CSV record (8 columns) into a model.Draw.
// The numbers and stars are normalized (sorted) so that downstream
// code can compare draws with simple equality.
func parseRow(rec []string) (model.Draw, error) {
	if len(rec) != 8 {
		return model.Draw{}, fmt.Errorf("expected 8 columns, got %d", len(rec))
	}
	t, err := time.Parse("2006-01-02", rec[0])
	if err != nil {
		return model.Draw{}, fmt.Errorf("parse date %q: %w", rec[0], err)
	}
	cols := [7]int{}
	for i := 1; i < 8; i++ {
		n, err := strconv.Atoi(rec[i])
		if err != nil {
			return model.Draw{}, fmt.Errorf("parse column %d (%q): %w", i+1, rec[i], err)
		}
		cols[i-1] = n
	}
	d := model.Draw{
		Date: t,
		N1:   cols[0], N2: cols[1], N3: cols[2], N4: cols[3], N5: cols[4],
		S1:   cols[5], S2: cols[6],
	}
	return d.Normalize(), nil
}

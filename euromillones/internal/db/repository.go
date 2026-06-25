// Package db provides a SQLite repository for Euromillones draws.
//
// The driver used is modernc.org/sqlite: a pure-Go translation of
// the SQLite C library, which means no CGO toolchain is required.
package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/vhdez/euromillones/internal/model"
)

//go:embed schema.sql
var schemaSQL string

// Repository wraps a *sql.DB and exposes the operations needed by
// the ingest pipeline.
type Repository struct {
	db *sql.DB
}

// Open opens (or creates) a SQLite database at the given path and
// applies the embedded schema.
func Open(path string) (*Repository, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}
	// SQLite does not benefit from a real connection pool and the
	// modernc driver recommends serializing access to in-memory or
	// single-file databases.
	conn.SetMaxOpenConns(1)

	if _, err := conn.Exec(schemaSQL); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &Repository{db: conn}, nil
}

// Close releases the underlying database connection.
func (r *Repository) Close() error {
	if r == nil || r.db == nil {
		return nil
	}
	if err := r.db.Close(); err != nil {
		return fmt.Errorf("close db: %w", err)
	}
	return nil
}

// Count returns the number of rows currently stored.
func (r *Repository) Count() (int, error) {
	var n int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM draws").Scan(&n); err != nil {
		return 0, fmt.Errorf("count draws: %w", err)
	}
	return n, nil
}

// Insert stores the given draws. Draws with a date already present
// in the database are silently skipped (UNIQUE constraint + INSERT
// OR IGNORE) so the operation is idempotent.
//
// The number of rows actually written is returned.
func (r *Repository) Insert(draws []model.Draw) (int, error) {
	if len(draws) == 0 {
		return 0, nil
	}
	tx, err := r.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO draws
		(date, n1, n2, n3, n4, n5, s1, s2)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return 0, fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	for _, d := range draws {
		if err := d.Validate(); err != nil {
			_ = tx.Rollback()
			return inserted, fmt.Errorf("validate draw %s: %w", d.Date.Format("2006-01-02"), err)
		}
		dateStr := d.Date.Format("2006-01-02")
		res, err := stmt.Exec(dateStr, d.N1, d.N2, d.N3, d.N4, d.N5, d.S1, d.S2)
		if err != nil {
			_ = tx.Rollback()
			return inserted, fmt.Errorf("exec insert %s: %w", dateStr, err)
		}
		if n, err := res.RowsAffected(); err == nil {
			inserted += int(n)
		}
	}
	if err := tx.Commit(); err != nil {
		return inserted, fmt.Errorf("commit: %w", err)
	}
	return inserted, nil
}

// GetAll returns every draw ordered by date ascending.
func (r *Repository) GetAll() ([]model.Draw, error) {
	rows, err := r.db.Query(`SELECT date, n1, n2, n3, n4, n5, s1, s2
		FROM draws ORDER BY date ASC`)
	if err != nil {
		return nil, fmt.Errorf("query draws: %w", err)
	}
	defer rows.Close()

	var out []model.Draw
	for rows.Next() {
		var dateStr string
		var d model.Draw
		if err := rows.Scan(&dateStr, &d.N1, &d.N2, &d.N3, &d.N4, &d.N5, &d.S1, &d.S2); err != nil {
			return nil, fmt.Errorf("scan draw: %w", err)
		}
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, fmt.Errorf("parse date %q: %w", dateStr, err)
		}
		d.Date = t
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate draws: %w", err)
	}
	return out, nil
}

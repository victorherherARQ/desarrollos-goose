// Command ingest downloads (or uses the cached) Euromillones CSV
// and writes every draw into a local SQLite database.
//
// In F1-F3 it only consumes the cached CSV at data/results.csv.
// The download step is wired but the HTTP/scraping pieces are
// implemented in a later phase.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/vhdez/euromillones/internal/db"
	"github.com/vhdez/euromillones/internal/downloader"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("ingest: %v", err)
	}
}

func run() error {
	var (
		csvPath  = flag.String("csv", "data/results.csv", "path to the Euromillones CSV")
		dbPath   = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		download = flag.Bool("download", false, "(not implemented yet) re-download the CSV before ingesting")
	)
	flag.Parse()

	if *download {
		// Wired for the future; the scraper/HTTP code lives in
		// a later phase. We fail loudly so the operator knows.
		return fmt.Errorf("download flag is not implemented in this phase")
	}

	if _, err := os.Stat(*csvPath); err != nil {
		return fmt.Errorf("csv not found at %q: %w (use -download once it is wired)", *csvPath, err)
	}

	draws, err := downloader.LoadCSV(*csvPath)
	if err != nil {
		return fmt.Errorf("load csv: %w", err)
	}
	fmt.Fprintf(os.Stderr, "loaded %d draws from %s\n", len(draws), *csvPath)

	if err := os.MkdirAll(filepath.Dir(*dbPath), 0o755); err != nil {
		return fmt.Errorf("mkdir db dir: %w", err)
	}
	repo, err := db.Open(*dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer repo.Close()

	inserted, err := repo.Insert(draws)
	if err != nil {
		return fmt.Errorf("insert draws: %w", err)
	}
	total, err := repo.Count()
	if err != nil {
		return fmt.Errorf("count draws: %w", err)
	}

	fmt.Fprintf(os.Stderr, "inserted %d new draws (skipped %d duplicates)\n",
		inserted, len(draws)-inserted)
	fmt.Fprintf(os.Stderr, "database now holds %d draws at %s\n", total, *dbPath)
	return nil
}

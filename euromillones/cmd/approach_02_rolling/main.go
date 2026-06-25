// Command approach_02_rolling runs the "rolling window" statistical
// approach over the Euromillones draw corpus.
//
// It slides a fixed-size window across the chronological draws
// and reports per-window summary statistics (mean of the sum of
// the five main numbers, the population std, and the list of
// "hot" numbers whose per-draw frequency in the window exceeds
// 1.5x the corpus average). It also runs the regime-change
// detector and prints the flagged window indices.
//
// Output:
//   - Markdown tables on stdout.
//   - JSON dump of the same data in reports/approach_02_rolling.json.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/vhdez/euromillones/internal/analysis"
	"github.com/vhdez/euromillones/internal/db"
	"github.com/vhdez/euromillones/internal/model"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("approach_02_rolling: %v", err)
	}
}

func run() error {
	var (
		dbPath = flag.String("db", "data/euromillones.db", "path to the SQLite database")
		outDir = flag.String("out", "reports", "directory where the JSON report is written")
		window = flag.Int("window", 50, "rolling window size in draws")
		topW   = flag.Int("top", 10, "show only the first N window stats")
	)
	flag.Parse()

	repo, err := db.Open(*dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer repo.Close()

	draws, err := repo.GetAll()
	if err != nil {
		return fmt.Errorf("read draws: %w", err)
	}
	if len(draws) == 0 {
		return fmt.Errorf("no draws in %s (run cmd/ingest first)", *dbPath)
	}

	ws := analysis.RollingWindow(draws, *window)
	means := analysis.RollingSumMean(draws, *window)
	flagged := analysis.DetectRegimeChanges(draws, *window)

	printRollingReport(os.Stdout, draws, *window, ws, means, flagged, *topW)

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", *outDir, err)
	}
	jsonPath := filepath.Join(*outDir, "approach_02_rolling.json")
	if err := writeRollingJSON(jsonPath, draws, *window, ws, means, flagged); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "approach_02_rolling: JSON written to %s\n", jsonPath)
	return nil
}

// printRollingReport renders the Markdown tables.
func printRollingReport(out *os.File, draws []model.Draw, window int,
	ws []analysis.WindowStat, means []float64, flagged []int, topW int) {
	fmt.Fprintln(out, "# Approach 02 — Rolling window analysis")
	fmt.Fprintf(out, "_Source: %d draws, window size: %d_\n\n", len(draws), window)

	// Mean trajectory summary.
	fmt.Fprintln(out, "## Rolling mean trajectory (summary)")
	if len(means) == 0 {
		fmt.Fprintln(out, "_No positions — corpus shorter than the window._")
	} else {
		var sumMin, sumMax, sumFirst, sumLast float64
		sumMin = means[0]
		sumMax = means[0]
		sumFirst = means[0]
		sumLast = means[len(means)-1]
		for _, m := range means {
			if m < sumMin {
				sumMin = m
			}
			if m > sumMax {
				sumMax = m
			}
		}
		fmt.Fprintln(out, "| Metric | Value |")
		fmt.Fprintln(out, "|---|---:|")
		fmt.Fprintf(out, "| Positions | %d |\n", len(means))
		fmt.Fprintf(out, "| First mean | %.4f |\n", sumFirst)
		fmt.Fprintf(out, "| Last mean  | %.4f |\n", sumLast)
		fmt.Fprintf(out, "| Min mean   | %.4f |\n", sumMin)
		fmt.Fprintf(out, "| Max mean   | %.4f |\n", sumMax)
	}
	fmt.Fprintln(out)

	// Per-window stats (truncated to topW).
	fmt.Fprintf(out, "## Per-window statistics (first %d of %d)\n\n", topW, len(ws))
	fmt.Fprintln(out, "| Start | End | SumMean | SumStd | HotNumbers |")
	fmt.Fprintln(out, "|---:|---:|---:|---:|---|")
	for i := 0; i < topW && i < len(ws); i++ {
		st := ws[i]
		hotStr := joinInts(st.HotNumbers, ",")
		if hotStr == "" {
			hotStr = "—"
		}
		fmt.Fprintf(out, "| %d | %d | %.4f | %.4f | %s |\n",
			st.Start, st.End, st.SumMean, st.SumStd, hotStr)
	}
	fmt.Fprintln(out)

	// Regime changes.
	fmt.Fprintln(out, "## Detected regime changes (Welch t-test, p < 0.01)")
	if len(flagged) == 0 {
		fmt.Fprintln(out, "_No windows flagged._")
	} else {
		fmt.Fprintln(out, "| Window start | Window end | Window mean | Rest mean |")
		fmt.Fprintln(out, "|---:|---:|---:|---:|")
		for _, idx := range flagged {
			end := idx + window - 1
			mean := means[idx]
			// Rest mean: average of the other positions' means.
			var rest float64
			var count int
			for i, m := range means {
				if i >= idx && i <= end {
					continue
				}
				rest += m
				count++
			}
			if count > 0 {
				rest /= float64(count)
			}
			fmt.Fprintf(out, "| %d | %d | %.4f | %.4f |\n",
				idx, end, mean, rest)
		}
	}
}

// joinInts is a small helper for rendering a list of ints.
func joinInts(xs []int, sep string) string {
	if len(xs) == 0 {
		return ""
	}
	out := fmt.Sprintf("%d", xs[0])
	for _, x := range xs[1:] {
		out += sep + fmt.Sprintf("%d", x)
	}
	return out
}

// rollingReport is the on-disk JSON shape.
type rollingReport struct {
	Generated       string                  `json:"generated_at"`
	NumDraws        int                     `json:"num_draws"`
	Window          int                     `json:"window"`
	NumPositions    int                     `json:"num_positions"`
	MeanMin         float64                 `json:"mean_min"`
	MeanMax         float64                 `json:"mean_max"`
	MeanFirst       float64                 `json:"mean_first"`
	MeanLast        float64                 `json:"mean_last"`
	FlaggedIndices  []int                   `json:"flagged_indices"`
	Windows         []analysis.WindowStat   `json:"windows"`
}

func writeRollingJSON(path string, draws []model.Draw, window int,
	ws []analysis.WindowStat, means []float64, flagged []int) error {
	rep := rollingReport{
		Generated:      time.Now().Format(time.RFC3339),
		NumDraws:       len(draws),
		Window:         window,
		NumPositions:   len(ws),
		FlaggedIndices: flagged,
		Windows:        ws,
	}
	if len(means) > 0 {
		rep.MeanFirst = means[0]
		rep.MeanLast = means[len(means)-1]
		rep.MeanMin = means[0]
		rep.MeanMax = means[0]
		for _, m := range means {
			if m < rep.MeanMin {
				rep.MeanMin = m
			}
			if m > rep.MeanMax {
				rep.MeanMax = m
			}
		}
	} else {
		rep.MeanMin = math.NaN()
		rep.MeanMax = math.NaN()
		rep.MeanFirst = math.NaN()
		rep.MeanLast = math.NaN()
	}
	data, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// guard against the model import going unused if we trim this
// file down later; ensures the cmd compiles standalone.
var _ = model.NumNumbers

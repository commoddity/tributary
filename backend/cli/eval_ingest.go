package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/backend/corpus"
	"github.com/commoddity/tributary/backend/evals"
)

const evalIngestUsage = `Usage: tributary eval ingest --manifest PATH [--out DIR] [--json]

Walks a JSONL manifest of local files through the real extractor, scores each
book's extracted shape (bare paths, sections, chapters, apparatus share and
shape classes) and diffs the result against the previous scorecard in
backend/evals/out/ingest/scorecard.json. It uses no model, no database and no
network.

  --manifest PATH   JSONL manifest of local file items (required)
  --out DIR         directory for scorecard.json (default backend/evals/out/ingest)
  --json            print the scorecard as JSON instead of a table
  --stored          prove stored rows are rewritten against a throwaway database

Exit status is 1 when any multi-section work carries a bare Section N path or
cannot be extracted. A genuinely one-section book and a page-per-file book both
pass; the page-per-file shape is recorded rather than called a chapter failure.
`

func evalIngest(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("eval ingest", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	manifestPath := fs.String("manifest", "", "JSONL manifest of local file items")
	outDir := fs.String("out", filepath.Join(evals.PrivateOutDir, "ingest"), "directory for scorecard.json")
	asJSON := fs.Bool("json", false, "print the scorecard as JSON")
	stored := fs.Bool("stored", false, "prove stored rows are rewritten against a throwaway database")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stdout, evalIngestUsage)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "tributary: eval ingest flags: %v\n", err)
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintln(stderr, "tributary: eval ingest does not take arguments")
		return 2
	}
	if strings.TrimSpace(*manifestPath) == "" {
		_, _ = fmt.Fprintf(stderr, "tributary: eval ingest needs --manifest\n\n%s", evalIngestUsage)
		return 2
	}
	items, itemErrs, err := corpus.LoadManifestFile(*manifestPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: %v\n", err)
		return 1
	}
	if len(itemErrs) > 0 {
		_, _ = fmt.Fprintf(stderr, "tributary: manifest has %d error(s): %s\n", len(itemErrs), itemErrs[0].Message)
		return 1
	}
	if *stored {
		return evalIngestStored(items, stdout, stderr)
	}
	card, failed := surveyItems(items)
	prev, err := evals.ReadScorecard(filepath.Join(*outDir, "scorecard.json"))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: read previous scorecard: %v\n", err)
		return 1
	}
	if err := evals.WriteScorecard(filepath.Join(*outDir, "scorecard.json"), card); err != nil {
		_, _ = fmt.Fprintf(stderr, "tributary: write scorecard: %v\n", err)
		return 1
	}
	if *asJSON {
		raw, _ := json.MarshalIndent(card, "", "  ")
		_, _ = fmt.Fprintln(stdout, string(raw))
	} else {
		printScorecard(stdout, card, prev)
	}
	if failed {
		return 1
	}
	return 0
}

func surveyItems(items []corpus.Item) (evals.Scorecard, bool) {
	var card evals.Scorecard
	failed := false
	ctx := context.Background()
	for _, item := range items {
		work := evals.SurveyWork{Title: item.Title, Kind: string(item.Kind)}
		if item.Locator != corpus.LocatorFile {
			work.Error = "only local file items can be surveyed offline"
			work.Gate = true
			failed = true
			card.Works = append(card.Works, work)
			continue
		}
		body, err := corpus.Extract(ctx, item, corpus.Options{})
		if err != nil {
			work.Error = err.Error()
			work.Gate = true
			failed = true
			card.Works = append(card.Works, work)
			continue
		}
		work.Score = evals.ScoreIngest(body)
		work.Shapes = evals.ShapeFlags(work.Score)
		work.Gate = evals.SurveyGateFails(work.Score)
		if work.Gate {
			failed = true
		}
		card.Works = append(card.Works, work)
	}
	return card, failed
}

func printScorecard(w io.Writer, card, prev evals.Scorecard) {
	_, _ = fmt.Fprintf(w, "%-36s %6s %6s %5s %6s %5s %7s %s\n",
		"WORK", "SECS", "PTHS", "BARE", "CHAPS", "APPT", "SHAPE", "ERROR")
	for _, work := range card.Works {
		title := work.Title
		if len(title) > 34 {
			title = title[:33] + "…"
		}
		errText := work.Error
		if errText != "" {
			errText = "error"
		}
		_, _ = fmt.Fprintf(w, "%-36s %6d %6d %5d %6d %5d %7.2f %s\n",
			title, work.Score.Sections, work.Score.DistinctPaths, work.Score.BarePaths,
			work.Score.ChaptersFound, work.Score.Apparatus, work.Score.ApparatusShare, errText)
		if len(work.Shapes) > 0 {
			_, _ = fmt.Fprintf(w, "    shapes: %s\n", strings.Join(work.Shapes, ", "))
		}
	}
	changes := evals.CompareScorecards(prev, card)
	if len(changes) > 0 {
		_, _ = fmt.Fprintf(w, "\nchanged since last run: %d work(s)\n", len(changes))
		for _, c := range changes {
			_, _ = fmt.Fprintf(w, "  %s: sections %d→%d, bare %d→%d\n",
				c.Title, c.Before.Sections, c.After.Sections, c.Before.BarePaths, c.After.BarePaths)
		}
	}
	_ = os.Stdout
}

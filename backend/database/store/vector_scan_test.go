package store

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// recordingExec records the statements a scan setup issues, and can fail on one of them.
type recordingExec struct {
	statements []string
	args       [][]any
	// failOn makes the statement containing this text fail, for the error paths.
	failOn string
}

func (r *recordingExec) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	r.statements = append(r.statements, sql)
	r.args = append(r.args, args)
	if r.failOn != "" && strings.Contains(sql, r.failOn) {
		return pgconn.CommandTag{}, errors.New("boom")
	}
	return pgconn.CommandTag{}, nil
}

func TestApplyVectorScanSettingsIssuesIterativeScan(t *testing.T) {
	for _, limit := range []int{1, 5, efSearch, 200} {
		tx := &recordingExec{}
		if err := applyVectorScanSettings(t.Context(), tx, limit); err != nil {
			t.Fatalf("limit %d: %v", limit, err)
		}

		joined := strings.Join(tx.statements, "\n")
		for _, want := range []string{"hnsw.ef_search", "hnsw.iterative_scan", "hnsw.max_scan_tuples"} {
			if !strings.Contains(joined, want) {
				t.Fatalf("limit %d: the scan is not configured with %s; issued:\n%s", limit, want, joined)
			}
		}
		if got := tx.args[0][0]; got != strconv.Itoa(limit) {
			t.Fatalf("limit %d: ef_search = %v, want %s", limit, got, strconv.Itoa(limit))
		}
	}
}

func TestApplyVectorScanSettingsNamesTheFailedSetting(t *testing.T) {
	for _, setting := range []string{"hnsw.ef_search", "hnsw.iterative_scan", "hnsw.max_scan_tuples"} {
		tx := &recordingExec{failOn: setting}
		err := applyVectorScanSettings(t.Context(), tx, 10)
		if err == nil {
			t.Fatalf("%s: a refused setting reported success", setting)
		}
		if !strings.Contains(err.Error(), strings.TrimPrefix(setting, "hnsw.")) {
			t.Fatalf("%s: error = %v, want it to name the setting", setting, err)
		}
	}
}

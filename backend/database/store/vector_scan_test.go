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

// TestApplyVectorScanSettingsIssuesIterativeScan is the regression for an integration run
// that failed on CI and passed locally.
//
// HNSW post-filters: the index scan returns the ef_search nearest rows across the whole
// table and only then applies `embedding_set_id = $2`. Without `iterative_scan` the scan
// stops at that window, so once enough rows from other embedding sets sit closer to the
// query than a set's own rows, the set comes back short — the CI failure reported two rows
// held and one returned. `SearchCosineFiltered` had the setting and `SearchCosine` did not,
// so a behavioural test on a small local set could never see the difference: Postgres
// plans a two-row set as a primary-key scan and a sort, never touching HNSW. What can be
// checked here is the invariant itself, on the one function both paths now use.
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
		// The window must carry the caller's size, or a large limit silently truncates.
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
		// The sentence has to name which setting failed: all three run in one call, and
		// "store search: cosine" leaves the operator guessing which one pgvector rejected.
		if !strings.Contains(err.Error(), strings.TrimPrefix(setting, "hnsw.")) {
			t.Fatalf("%s: error = %v, want it to name the setting", setting, err)
		}
	}
}

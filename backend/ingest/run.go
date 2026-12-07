package ingest

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/backend/database/store"
)

// Run returns one ingest run and its items.
func (p *Pipeline) Run(ctx context.Context, id int64) (store.IngestRun, error) {
	if p.Store == nil {
		return store.IngestRun{}, ErrNotConfigured
	}
	run, err := p.Store.GetRun(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return store.IngestRun{}, pgx.ErrNoRows
		}
		return store.IngestRun{}, err
	}
	return run, nil
}

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/reading"
)

// Evidence is one passage a sub-agent kept, with the quote it cited.
type Evidence struct {
	ChunkID           int64
	DocumentID        int64
	SubQuestion       string
	Quote             string
	Note              string
	Title             string
	Kind              string
	SourceName        string
	Authors           []string
	PublishedAt       *time.Time
	DeepLink          string
	SourceLink        string
	SectionPath       []string
	Truncated         bool
	Locator           reading.Locator
	ReproducedWork    string
	ReproducedAuthors []string
}

// SaveEvidence upserts one item and returns nothing; a replayed sub-agent
// updates the row instead of duplicating it.
func (s *Store) SaveEvidence(ctx context.Context, jobID uuid.UUID, e Evidence) error {
	locator, err := json.Marshal(e.Locator)
	if err != nil {
		return err
	}
	authors := e.Authors
	if authors == nil {
		authors = []string{}
	}
	path := e.SectionPath
	if path == nil {
		path = []string{}
	}
	var published pgtype.Timestamptz
	if e.PublishedAt != nil {
		published = timestamptz(*e.PublishedAt)
	}
	return db.New(s.pool).UpsertResearchEvidence(ctx, db.UpsertResearchEvidenceParams{
		JobID: pgUUID(jobID), SubQuestionID: e.SubQuestion, ChunkID: e.ChunkID,
		DocumentID: e.DocumentID, Quote: e.Quote, Note: e.Note, Locator: locator,
		Title: e.Title, Kind: e.Kind, SourceName: e.SourceName, Authors: authors,
		PublishedAt: published, DeepLink: e.DeepLink, SourceLink: e.SourceLink,
		SectionPath: path, Truncated: e.Truncated,
		ReproducedWork: e.ReproducedWork, ReproducedAuthors: nonNilStrings(e.ReproducedAuthors),
	})
}

// FinishHarvest marks one sub-question done under the text it answered, so a
// resumed harvest skips it and an edited question is read again.
func (s *Store) FinishHarvest(ctx context.Context, jobID uuid.UUID, subQuestion, signature string, kept, dropped int) error {
	return db.New(s.pool).FinishResearchHarvest(ctx, db.FinishResearchHarvestParams{
		JobID: pgUUID(jobID), SubQuestionID: subQuestion, Signature: signature,
		Kept: int32(kept), Dropped: int32(dropped),
	})
}

// FinishedHarvests lists the sub-questions a previous run completed, with the
// text signature each answered.
func (s *Store) FinishedHarvests(ctx context.Context, jobID uuid.UUID) (map[string]string, error) {
	rows, err := db.New(s.pool).ListFinishedHarvests(ctx, pgUUID(jobID))
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.SubQuestionID] = row.Signature
	}
	return out, nil
}

// CountEvidence is how many rows this job has.
func (s *Store) CountEvidence(ctx context.Context, jobID uuid.UUID) (int, error) {
	n, err := db.New(s.pool).CountResearchEvidence(ctx, pgUUID(jobID))
	return int(n), err
}

// EvidenceRow is one stored evidence item as the writer reads it.
type EvidenceRow struct {
	ChunkID     int64
	DocumentID  int64
	SubQuestion string
	Quote       string
	Note        string
	Title       string
	Kind        string
	SourceName  string
	Authors     []string
	PublishedAt *time.Time
	DeepLink    string
	SourceLink  string
	SectionPath []string
	Truncated   bool
	// Locator is carried so the report can build the same citation payload a
	// chat answer uses, which is what lets a research report reuse the chat
	// citation chips instead of inventing a second style.
	Locator           reading.Locator
	ReproducedWork    string
	ReproducedAuthors []string
}

// ListEvidence returns the job's evidence in reading order.
func (s *Store) ListEvidence(ctx context.Context, jobID uuid.UUID) ([]EvidenceRow, error) {
	rows, err := db.New(s.pool).ListResearchEvidence(ctx, pgUUID(jobID))
	if err != nil {
		return nil, err
	}
	out := make([]EvidenceRow, len(rows))
	for i, row := range rows {
		var published *time.Time
		if row.PublishedAt.Valid {
			t := row.PublishedAt.Time
			published = &t
		}
		out[i] = EvidenceRow{
			ChunkID: row.ChunkID, DocumentID: row.DocumentID, SubQuestion: row.SubQuestionID,
			Quote: row.Quote, Note: row.Note, Title: row.Title, Kind: row.Kind,
			SourceName: row.SourceName, Authors: row.Authors, PublishedAt: published,
			DeepLink: row.DeepLink, SourceLink: row.SourceLink,
			SectionPath: row.SectionPath, Truncated: row.Truncated,
			ReproducedWork: row.ReproducedWork, ReproducedAuthors: copyStrings(row.ReproducedAuthors),
		}
		if len(row.Locator) > 0 {
			_ = json.Unmarshal(row.Locator, &out[i].Locator)
		}
	}
	return out, nil
}

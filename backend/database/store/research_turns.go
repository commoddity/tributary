package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// Message kinds a conversation can hold. Chat is the default.
const (
	MessageKindChat             = "chat"
	MessageKindResearchPlan     = "research_plan"
	MessageKindResearchProgress = "research_progress"
	MessageKindResearchReport   = "research_report"
)

// ResearchTurn is one message written by a research step. The content is the
// plain sentence the thread shows; payload is the structured part the chat view
// renders (a plan, a report), and is nil for a progress line.
type ResearchTurn struct {
	ConversationID uuid.UUID
	Kind           string
	Content        string
	Payload        any
	Citations      []StoredCitation
}

func (s *Store) ReplaceResearchPlanTurn(ctx context.Context, conversationID, jobID uuid.UUID, content string, payload any) (bool, error) {
	if payload == nil {
		return false, nil
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	n, err := db.New(s.pool).UpdateResearchPlanTurn(ctx, db.UpdateResearchPlanTurnParams{
		Content: content, Payload: raw,
		ConversationID: pgUUID(conversationID), JobID: jobID.String(),
	})
	if err != nil {
		return false, fmt.Errorf("store: update plan turn: %w", err)
	}
	return n > 0, nil
}

// AppendResearchTurn writes one research message into a conversation and
// returns its id. Citations are written in the same transaction, so a reloaded
// thread shows the same chips as the live one.
func (s *Store) AppendResearchTurn(ctx context.Context, turn ResearchTurn) (uuid.UUID, error) {
	id := uuid.New()
	var payload []byte
	if turn.Payload != nil {
		raw, err := json.Marshal(turn.Payload)
		if err != nil {
			return uuid.Nil, err
		}
		payload = raw
	}
	err := s.WithinTx(ctx, func(q db.Querier) error {
		if _, err := q.InsertMessage(ctx, db.InsertMessageParams{
			ID: pgUUID(id), ConversationID: pgUUID(turn.ConversationID),
			Role: "assistant", Content: turn.Content, Kind: turn.Kind, Payload: payload,
		}); err != nil {
			return fmt.Errorf("store: insert research turn: %w", err)
		}
		for _, c := range turn.Citations {
			loc, err := json.Marshal(c.Locator)
			if err != nil {
				return fmt.Errorf("store: marshal locator: %w", err)
			}
			if err := q.InsertMessageCitation(ctx, db.InsertMessageCitationParams{
				MessageID: pgUUID(id), N: int32(c.N), ChunkID: c.ChunkID,
				DocumentID: c.DocumentID, Title: c.Title, Kind: c.Kind, Source: c.Source,
				PublishedAt: publishedAtOrNull(c.PublishedAt), Quote: c.Quote, Locator: loc,
				DeepLink: c.DeepLink, SourceName: c.SourceName, SourceUrl: c.SourceURL,
				Authors: nonNilStrings(c.Authors), SourceLink: c.SourceLink,
				ReproducedWork: c.ReproducedWork, ReproducedAuthors: nonNilStrings(c.ReproducedAuthors),
				Claim: c.Claim,
			}); err != nil {
				return fmt.Errorf("store: insert turn citation: %w", err)
			}
		}
		return q.TouchConversationForResearch(ctx, pgUUID(turn.ConversationID))
	})
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func payloadRevision(payload any) int {
	switch p := payload.(type) {
	case map[string]any:
		return intField(p["revision"])
	case interface{ Revision() int }:
		return p.Revision()
	case nil:
		return 0
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return 0
	}
	var raw struct {
		Revision int `json:"revision"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return 0
	}
	return raw.Revision
}

func intField(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	case string:
		i, _ := strconv.Atoi(n)
		return i
	case []byte:
		i, _ := strconv.Atoi(string(n))
		return i
	}
	return 0
}

// ReplaceResearchReportTurn rewrites the report turn a job already wrote and swaps its
// citations, so a review round updates the reader's report instead of appending a second
// one. A higher revision replaces it even when narrower; an equal or lower revision citing
// fewer sources leaves the wider one standing.
func (s *Store) ReplaceResearchReportTurn(ctx context.Context, turn ResearchTurn, jobID uuid.UUID) (found, replaced bool, err error) {
	raw, err := json.Marshal(turn.Payload)
	if err != nil {
		return false, false, err
	}
	err = s.WithinTx(ctx, func(q db.Querier) error {
		existing, err := q.ResearchReportTurnForJob(ctx, db.ResearchReportTurnForJobParams{
			ConversationID: pgUUID(turn.ConversationID), JobID: jobID.String(),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("store: read report turn: %w", err)
		}
		found = true
		priorRev, nextRev := intField(existing.Revision), payloadRevision(turn.Payload)
		if priorRev > 0 && nextRev > 0 {
			if nextRev < priorRev {
				return nil
			}
			if nextRev == priorRev && existing.Citations > int32(len(turn.Citations)) {
				return nil
			}
		} else if existing.Citations > int32(len(turn.Citations)) {
			return nil
		}
		messageID, err := q.UpdateResearchReportTurn(ctx, db.UpdateResearchReportTurnParams{
			Content: turn.Content, Payload: raw,
			ConversationID: pgUUID(turn.ConversationID), JobID: jobID.String(),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("store: update report turn: %w", err)
		}
		replaced = true
		if err := q.DeleteMessageCitations(ctx, messageID); err != nil {
			return fmt.Errorf("store: delete report citations: %w", err)
		}
		for _, c := range turn.Citations {
			loc, err := json.Marshal(c.Locator)
			if err != nil {
				return fmt.Errorf("store: marshal locator: %w", err)
			}
			if err := q.InsertMessageCitation(ctx, db.InsertMessageCitationParams{
				MessageID: messageID, N: int32(c.N), ChunkID: c.ChunkID,
				DocumentID: c.DocumentID, Title: c.Title, Kind: c.Kind, Source: c.Source,
				PublishedAt: publishedAtOrNull(c.PublishedAt), Quote: c.Quote, Locator: loc,
				DeepLink: c.DeepLink, SourceName: c.SourceName, SourceUrl: c.SourceURL,
				Authors: nonNilStrings(c.Authors), SourceLink: c.SourceLink,
				ReproducedWork: c.ReproducedWork, ReproducedAuthors: nonNilStrings(c.ReproducedAuthors),
				Claim: c.Claim,
			}); err != nil {
				return fmt.Errorf("store: insert report citation: %w", err)
			}
		}
		return q.TouchConversationForResearch(ctx, pgUUID(turn.ConversationID))
	})
	if err != nil {
		return false, false, err
	}
	return found, replaced, nil
}

// LinkResearchJob attaches a job to the conversation that asked for it.
func (s *Store) LinkResearchJob(ctx context.Context, jobID, conversationID uuid.UUID) error {
	_, err := s.pool.Exec(ctx,
		"UPDATE research_jobs SET conversation_id = $1 WHERE id = $2",
		pgUUID(conversationID), pgUUID(jobID))
	return err
}

// ResearchJobConversation is the conversation a job belongs to, if any.
func (s *Store) ResearchJobConversation(ctx context.Context, jobID uuid.UUID) (uuid.UUID, bool) {
	var conv pgtype.UUID
	if err := s.pool.QueryRow(ctx, "SELECT conversation_id FROM research_jobs WHERE id = $1", pgUUID(jobID)).Scan(&conv); err != nil {
		return uuid.Nil, false
	}
	if !conv.Valid {
		return uuid.Nil, false
	}
	return uuidFromPg(conv), true
}

func publishedAtOrNull(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return timestamptz(*t)
}

package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
)

// ErrConversationNotFound reports a missing conversation for the owner.
var ErrConversationNotFound = errors.New("store: conversation not found")

// ChatTurn is one user question and a reserved assistant message row.
type ChatTurn struct {
	ConversationID     uuid.UUID
	UserMessageID      uuid.UUID
	AssistantMessageID uuid.UUID
}

// StoredCitation is one persisted citation row.
type StoredCitation struct {
	N           int
	ChunkID     int64
	DocumentID  int64
	Title       string
	Kind        string
	Source      string
	PublishedAt *time.Time
	Quote       string
	Locator     reading.Locator
	DeepLink    string
	// Provenance is captured at answer time so a replayed conversation shows
	// the same author, publication and outbound link as the live citation.
	SourceName string
	SourceURL  string
	Authors    []string
	SourceLink string
}

// AssistantSave finishes one assistant message after streaming.
type AssistantSave struct {
	MessageID     uuid.UUID
	Content       string
	Model         string
	Provider      string
	PromptVersion string
	Usage         model.Usage
	DoneReceived  bool
	Citations     []StoredCitation
}

// ConversationSummary is one row for the list endpoint.
type ConversationSummary struct {
	ID        uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	Title     string
	Archived  bool
}

// ConversationDetail is a conversation with messages and citations.
type ConversationDetail struct {
	ConversationSummary
	Messages []ConversationMessage
}

// ConversationMessage is one message in a conversation detail response.
type ConversationMessage struct {
	ID      uuid.UUID
	Role    string
	Content string
	// Kind is chat, research_plan, research_progress or research_report.
	Kind string
	// Payload is the structured part a research turn carries: the plan or the
	// report. Nil for chat.
	Payload       json.RawMessage
	Model         string
	Provider      string
	PromptVersion string
	Usage         model.Usage
	CreatedAt     time.Time
	Citations     []StoredCitation
}

// BeginChatTurn creates or loads a conversation and inserts the user turn.
func (s *Store) BeginChatTurn(ctx context.Context, owner string, convID *uuid.UUID, userText string) (ChatTurn, error) {
	var turn ChatTurn
	err := s.WithinTx(ctx, func(q db.Querier) error {
		var cid pgtype.UUID
		if convID == nil {
			nu := uuid.New()
			row, err := q.InsertConversation(ctx, db.InsertConversationParams{
				ID: pgUUID(nu), OwnerSubject: owner,
			})
			if err != nil {
				return fmt.Errorf("store: insert conversation: %w", err)
			}
			cid = row.ID
			turn.ConversationID = nu
		} else {
			row, err := q.GetConversationByID(ctx, db.GetConversationByIDParams{
				ID: pgUUID(*convID), OwnerSubject: owner,
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return ErrConversationNotFound
				}
				return fmt.Errorf("store: get conversation: %w", err)
			}
			cid = row.ID
			turn.ConversationID = *convID
		}
		uid := uuid.New()
		if _, err := q.InsertMessage(ctx, db.InsertMessageParams{
			ID: pgUUID(uid), ConversationID: cid, Role: "user", Content: userText,
			Kind: MessageKindChat,
		}); err != nil {
			return fmt.Errorf("store: insert user message: %w", err)
		}
		turn.UserMessageID = uid
		aid := uuid.New()
		if _, err := q.InsertMessage(ctx, db.InsertMessageParams{
			ID: pgUUID(aid), ConversationID: cid, Role: "assistant", Content: "",
			Kind: MessageKindChat,
		}); err != nil {
			return fmt.Errorf("store: insert assistant message: %w", err)
		}
		turn.AssistantMessageID = aid
		if err := q.TouchConversation(ctx, db.TouchConversationParams{ID: cid, OwnerSubject: owner}); err != nil {
			return fmt.Errorf("store: touch conversation: %w", err)
		}
		return nil
	})
	if err != nil {
		return ChatTurn{}, err
	}
	return turn, nil
}

// StartResearchThread opens a conversation for a research question and records
// the question as its user turn.
//
// It does not reserve an empty assistant message. BeginChatTurn does, because a
// chat answer streams into that row; a research turn is written by the step, so
// the reserved row would stay empty and render as a blank bubble between the
// question and the plan.
func (s *Store) StartResearchThread(ctx context.Context, owner, question string) (uuid.UUID, error) {
	id := uuid.New()
	err := s.WithinTx(ctx, func(q db.Querier) error {
		row, err := q.InsertConversation(ctx, db.InsertConversationParams{
			ID: pgUUID(id), OwnerSubject: owner,
		})
		if err != nil {
			return fmt.Errorf("store: insert conversation: %w", err)
		}
		if _, err := q.InsertMessage(ctx, db.InsertMessageParams{
			ID: pgUUID(uuid.New()), ConversationID: row.ID, Role: "user", Content: question,
			Kind: MessageKindChat,
		}); err != nil {
			return fmt.Errorf("store: insert user message: %w", err)
		}
		return q.TouchConversation(ctx, db.TouchConversationParams{
			ID: row.ID, OwnerSubject: owner,
		})
	})
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// HighestCitationNumber is the largest citation number already used in a
// conversation, or zero.
//
// Numbers are per conversation: a reader following [4] expects it to mean one
// passage for as long as the chat lasts, so a second answer continues from the
// highest number already shown rather than restarting at 1.
func (s *Store) HighestCitationNumber(ctx context.Context, conversationID uuid.UUID) (int, error) {
	n, err := db.New(s.pool).HighestCitationNumber(ctx, pgUUID(conversationID))
	if err != nil {
		return 0, fmt.Errorf("store: highest citation number: %w", err)
	}
	return int(n), nil
}

// AppendUserTurn writes one user message into a thread the owner already has.
// It returns ErrConversationNotFound when the thread is missing or belongs to
// someone else, so a caller cannot write into a thread it does not own.
func (s *Store) AppendUserTurn(ctx context.Context, owner string, conversationID uuid.UUID, text string) error {
	return s.appendUserTurn(ctx, owner, conversationID, text, nil)
}

// AppendUserTurnWithWorks records the question together with the works the reader
// pinned to it.
//
// The prose already names them, but a name inside a sentence is not a control: the
// thread could only show a paragraph the reader had to re-read to see what the turn
// was scoped to. The payload is what the view turns into chips.
func (s *Store) AppendUserTurnWithWorks(ctx context.Context, owner string, conversationID uuid.UUID, text string, works []string) error {
	payload, err := json.Marshal(map[string]any{"focus_works": works})
	if err != nil {
		return err
	}
	return s.appendUserTurn(ctx, owner, conversationID, text, payload)
}

func (s *Store) appendUserTurn(ctx context.Context, owner string, conversationID uuid.UUID, text string, payload []byte) error {
	return s.WithinTx(ctx, func(q db.Querier) error {
		row, err := q.GetConversationByID(ctx, db.GetConversationByIDParams{
			ID: pgUUID(conversationID), OwnerSubject: owner,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrConversationNotFound
			}
			return fmt.Errorf("store: get conversation: %w", err)
		}
		if _, err := q.InsertMessage(ctx, db.InsertMessageParams{
			ID: pgUUID(uuid.New()), ConversationID: row.ID, Role: "user", Content: text,
			Kind: MessageKindChat, Payload: payload,
		}); err != nil {
			return fmt.Errorf("store: insert user message: %w", err)
		}
		return q.TouchConversation(ctx, db.TouchConversationParams{
			ID: row.ID, OwnerSubject: owner,
		})
	})
}

// SaveAssistantMessage updates the assistant row and citation children.
func (s *Store) SaveAssistantMessage(ctx context.Context, in AssistantSave) error {
	return s.WithinTx(ctx, func(q db.Querier) error {
		var modelText, provText, promptText pgtype.Text
		if in.DoneReceived {
			modelText = pgtype.Text{String: in.Model, Valid: in.Model != ""}
			provText = pgtype.Text{String: in.Provider, Valid: in.Provider != ""}
			promptText = pgtype.Text{String: in.PromptVersion, Valid: in.PromptVersion != ""}
		}
		if err := q.UpdateAssistantMessage(ctx, db.UpdateAssistantMessageParams{
			ID:                pgUUID(in.MessageID),
			Content:           in.Content,
			Model:             modelText,
			Provider:          provText,
			PromptVersion:     promptText,
			InputTokens:       int32(in.Usage.InputTokens),
			OutputTokens:      int32(in.Usage.OutputTokens),
			ReasoningTokens:   int32(in.Usage.ReasoningTokens),
			CachedInputTokens: int32(in.Usage.CachedInputTokens),
		}); err != nil {
			return fmt.Errorf("store: update assistant: %w", err)
		}
		if err := q.DeleteMessageCitations(ctx, pgUUID(in.MessageID)); err != nil {
			return fmt.Errorf("store: delete citations: %w", err)
		}
		for _, c := range in.Citations {
			loc, err := json.Marshal(c.Locator)
			if err != nil {
				return fmt.Errorf("store: marshal locator: %w", err)
			}
			var pub pgtype.Timestamptz
			if c.PublishedAt != nil {
				pub = pgtype.Timestamptz{Time: *c.PublishedAt, Valid: true}
			}
			if err := q.InsertMessageCitation(ctx, db.InsertMessageCitationParams{
				MessageID: pgUUID(in.MessageID), N: int32(c.N), ChunkID: c.ChunkID,
				DocumentID: c.DocumentID, Title: c.Title, Kind: c.Kind, Source: c.Source,
				PublishedAt: pub, Quote: c.Quote, Locator: loc, DeepLink: c.DeepLink,
				SourceName: c.SourceName, SourceUrl: c.SourceURL, Authors: nonNilStrings(c.Authors),
				SourceLink: c.SourceLink,
			}); err != nil {
				return fmt.Errorf("store: insert citation: %w", err)
			}
		}
		return nil
	})
}

// ListConversations returns recent conversations for one owner.
func (s *Store) ListConversations(ctx context.Context, owner string, limit int) ([]ConversationSummary, error) {
	if limit < 1 {
		return nil, errLimit
	}
	rows, err := db.New(s.pool).ListConversations(ctx, db.ListConversationsParams{
		OwnerSubject: owner, Limit: int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("store: list conversations: %w", err)
	}
	out := make([]ConversationSummary, len(rows))
	for i, r := range rows {
		out[i] = ConversationSummary{
			ID:        uuidFromPg(r.ID),
			CreatedAt: r.CreatedAt.Time.UTC(),
			UpdatedAt: r.UpdatedAt.Time.UTC(),
			Title:     r.Title,
			Archived:  r.Archived,
		}
	}
	return out, nil
}

// SetConversationArchived archives or restores one conversation.
func (s *Store) SetConversationArchived(ctx context.Context, owner string, id uuid.UUID, archived bool) error {
	_, err := db.New(s.pool).SetConversationArchived(ctx, db.SetConversationArchivedParams{
		Archived: archived, ID: pgUUID(id), OwnerSubject: owner,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConversationNotFound
		}
		return fmt.Errorf("store: set conversation archived: %w", err)
	}
	return nil
}

// DeleteConversation removes one conversation and its messages.
func (s *Store) DeleteConversation(ctx context.Context, owner string, id uuid.UUID) error {
	rows, err := db.New(s.pool).DeleteConversation(ctx, db.DeleteConversationParams{
		ID: pgUUID(id), OwnerSubject: owner,
	})
	if err != nil {
		return fmt.Errorf("store: delete conversation: %w", err)
	}
	if rows == 0 {
		return ErrConversationNotFound
	}
	return nil
}

// GetConversation loads one conversation with messages and citations.
func (s *Store) GetConversation(ctx context.Context, owner string, id uuid.UUID) (ConversationDetail, error) {
	q := db.New(s.pool)
	conv, err := q.GetConversationByID(ctx, db.GetConversationByIDParams{
		ID: pgUUID(id), OwnerSubject: owner,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ConversationDetail{}, ErrConversationNotFound
		}
		return ConversationDetail{}, fmt.Errorf("store: get conversation: %w", err)
	}
	msgs, err := q.ListMessagesByConversation(ctx, pgUUID(id))
	if err != nil {
		return ConversationDetail{}, fmt.Errorf("store: list messages: %w", err)
	}
	detail := ConversationDetail{
		ConversationSummary: ConversationSummary{
			ID:        id,
			CreatedAt: conv.CreatedAt.Time.UTC(),
			UpdatedAt: conv.UpdatedAt.Time.UTC(),
		},
		Messages: make([]ConversationMessage, len(msgs)),
	}
	for i, m := range msgs {
		cm := ConversationMessage{
			ID: uuidFromPg(m.ID), Role: m.Role, Content: m.Content,
			Kind: m.Kind, Payload: m.Payload,
			CreatedAt: m.CreatedAt.Time.UTC(),
			Usage: model.Usage{
				InputTokens: int(m.InputTokens), OutputTokens: int(m.OutputTokens),
				ReasoningTokens: int(m.ReasoningTokens), CachedInputTokens: int(m.CachedInputTokens),
			},
		}
		if m.Model.Valid {
			cm.Model = m.Model.String
		}
		if m.Provider.Valid {
			cm.Provider = m.Provider.String
		}
		if m.PromptVersion.Valid {
			cm.PromptVersion = m.PromptVersion.String
		}
		if m.Role == "assistant" {
			cites, err := q.ListCitationsByMessage(ctx, m.ID)
			if err != nil {
				return ConversationDetail{}, fmt.Errorf("store: list citations: %w", err)
			}
			cm.Citations = make([]StoredCitation, len(cites))
			for j, c := range cites {
				cm.Citations[j] = citationFromRow(c)
			}
			cm.Citations = dedupeCitations(cm.Citations)
		}
		detail.Messages[i] = cm
	}
	return detail, nil
}

// dedupeCitations keeps the first citation per passage number.
func dedupeCitations(in []StoredCitation) []StoredCitation {
	seen := make(map[int]bool, len(in))
	out := in[:0]
	for _, c := range in {
		if seen[c.N] {
			continue
		}
		seen[c.N] = true
		out = append(out, c)
	}
	return out
}

func citationFromRow(c db.MessageCitation) StoredCitation {
	out := StoredCitation{
		N: int(c.N), ChunkID: c.ChunkID, DocumentID: c.DocumentID, Title: c.Title,
		Kind: c.Kind, Source: c.Source, Quote: c.Quote, DeepLink: c.DeepLink,
		SourceName: c.SourceName, SourceURL: c.SourceUrl, Authors: copyStrings(c.Authors),
		SourceLink: c.SourceLink,
	}
	if c.PublishedAt.Valid {
		t := c.PublishedAt.Time.UTC()
		out.PublishedAt = &t
	}
	if len(c.Locator) > 0 {
		_ = json.Unmarshal(c.Locator, &out.Locator)
	}
	return out
}

func pgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

// nonNilStrings turns a nil slice into an empty one.
//
// A nil Go slice is sent as SQL NULL, not as an empty array, so a NOT NULL
// `text[]` column rejects the whole row. pgx reports that as an error the
// caller may only log — which is how a citation can vanish from a saved answer
// with no visible failure.
func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func uuidFromPg(u pgtype.UUID) uuid.UUID {
	if !u.Valid {
		return uuid.Nil
	}
	return uuid.UUID(u.Bytes)
}

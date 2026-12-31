package research

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// ClarifyStore is the persistence one clarification needs. The store implements it.
type ClarifyStore interface {
	GetResearchJob(ctx context.Context, id uuid.UUID) (store.ResearchJob, error)
	LatestReport(ctx context.Context, jobID uuid.UUID) (report.Report, error)
	ResearchJobConversation(ctx context.Context, jobID uuid.UUID) (uuid.UUID, bool)
	BeginChatTurn(ctx context.Context, owner string, convID *uuid.UUID, userText string) (store.ChatTurn, error)
	SaveAssistantMessage(ctx context.Context, in store.AssistantSave) error
	HighestCitationNumber(ctx context.Context, conversationID uuid.UUID) (int, error)
}

// Get is the ownership check the route performs before it opens a stream.
//
// Another caller's job is ErrNotFound rather than a refusal, so a probe cannot tell a
// job it may not read from one that does not exist.
func (c CorpusClarifier) Get(ctx context.Context, owner string, id uuid.UUID) (View, error) {
	job, err := c.Store.GetResearchJob(ctx, id)
	if errors.Is(err, store.ErrResearchJobNotFound) {
		return View{}, ErrNotFound
	}
	if err != nil {
		return View{}, err
	}
	if job.Owner != owner {
		return View{}, ErrNotFound
	}
	return viewOf(job), nil
}

// CorpusClarifier answers a follow-up from the report a job wrote.
//
// It owns the thread write and the citation numbering, so the API handler stays
// transport: authorize, meter, forward events.
type CorpusClarifier struct {
	Store   ClarifyStore
	Engine  *clarify.Engine
	Prompts prompts.Loader
	Trace   TraceFunc
}

// Clarify answers a follow-up from the report this service's job wrote.
func (s *Service) Clarify(ctx context.Context, owner string, id uuid.UUID, question string, sink func(clarify.Event) error) error {
	if s.Clarifier.Store == nil {
		return store.ErrReportNotFound
	}
	return s.Clarifier.Clarify(ctx, owner, id, question, sink)
}

// AssemblePrompt reports the byte size of the prompt a clarification would send,
// so the route can reserve against the assembled prompt before it opens a stream.
// It gathers the report's passages and writes nothing.
func (s *Service) AssemblePrompt(ctx context.Context, owner string, id uuid.UUID, question string) (int, error) {
	if s.Clarifier.Store == nil {
		return 0, store.ErrReportNotFound
	}
	return s.Clarifier.AssemblePrompt(ctx, owner, id, question)
}

// AssemblePrompt reports the byte size of the prompt a clarification would send
// for the report's gathered passages, without starting a chat turn or saving.
func (c CorpusClarifier) AssemblePrompt(ctx context.Context, owner string, id uuid.UUID, question string) (int, error) {
	ctx = model.WithSubject(ctx, owner)
	rep, err := c.Store.LatestReport(ctx, id)
	if err != nil {
		return 0, err
	}
	if _, ok := c.Store.ResearchJobConversation(ctx, id); !ok {
		return 0, store.ErrReportNotFound
	}
	var documents []int64
	seen := map[int64]bool{}
	for _, src := range rep.Sources {
		if src.DocumentID != 0 && !seen[src.DocumentID] {
			seen[src.DocumentID] = true
			documents = append(documents, src.DocumentID)
		}
	}
	passages, err := c.Engine.Gather(ctx, question, rep.Sources, documents)
	if err != nil {
		return 0, err
	}
	tmpl, err := c.Prompts.Text(clarify.PromptFile)
	if err != nil {
		return 0, err
	}
	return clarify.PromptBytes(tmpl, question, passages), nil
}

// Clarify reads the report, gathers its cited works, streams the answer, and stores it
// as a chat turn with its citations.
func (c CorpusClarifier) Clarify(ctx context.Context, owner string, id uuid.UUID, question string, sink func(clarify.Event) error) error {
	ctx = model.WithSubject(ctx, owner)
	rep, err := c.Store.LatestReport(ctx, id)
	if err != nil {
		return err
	}
	conv, ok := c.Store.ResearchJobConversation(ctx, id)
	if !ok {
		return store.ErrReportNotFound
	}
	var documents []int64
	seen := map[int64]bool{}
	for _, src := range rep.Sources {
		if src.DocumentID != 0 && !seen[src.DocumentID] {
			seen[src.DocumentID] = true
			documents = append(documents, src.DocumentID)
		}
	}
	turn, err := c.Store.BeginChatTurn(ctx, owner, &conv, question)
	if err != nil {
		return err
	}
	start, _ := c.Store.HighestCitationNumber(ctx, conv)
	passages, err := c.Engine.Gather(ctx, question, rep.Sources, documents)
	if err != nil {
		return err
	}
	promptVer, _ := c.Prompts.Version("clarify_answer.prompt")
	c.Trace.record(ctx, c.Engine.Log, id, TraceEvent{
		Stage: "clarify", Kind: "clarify",
		Payload: clarifyRecord{
			Question: question, Unit: string(passages.Selection.Unit),
			ReportCited:    passages.Selection.ReportCited,
			ReportSupplied: passages.Selection.ReportSupplied,
			Supplied:       passages.Selection.Supplied, Omitted: passages.Selection.Omitted,
			Candidates: passages.Selection.Candidates, UsedTokens: passages.Selection.UsedTokens,
			BudgetTokens: passages.Selection.BudgetTokens, Keep: c.Engine.Keep,
			PromptVersion: promptVer, SuppliedChunkIDs: suppliedChunks(passages.Passages),
		},
	})
	if err := sink(clarify.Event{
		Type:           clarify.EventMeta,
		ConversationID: conv.String(), MessageID: turn.AssistantMessageID.String(),
	}); err != nil {
		return err
	}

	var content strings.Builder
	var cites []store.StoredCitation
	save := store.AssistantSave{MessageID: turn.AssistantMessageID, PromptVersion: promptVer}
	note := reducedSetNote(passages.Selection)
	forward := func(ev clarify.Event) error {
		switch ev.Type {
		case clarify.EventToken:
			content.WriteString(ev.Text)
		case clarify.EventCitation:
			cites = append(cites, store.StoredCitation{
				N: ev.N, ChunkID: ev.ChunkID, DocumentID: ev.DocumentID, Title: ev.Title,
				Kind: ev.Kind, Source: ev.Source, PublishedAt: ev.PublishedAt, Quote: ev.Quote,
				Locator: ev.Locator, DeepLink: ev.DeepLink, SourceName: ev.SourceName,
				SourceURL: ev.SourceURL, Authors: ev.Authors, SourceLink: ev.SourceLink,
				ReproducedWork: ev.ReproducedWork, ReproducedAuthors: append([]string(nil), ev.ReproducedAuthors...),
				Claim: ev.Claim,
			})
		case clarify.EventDone:
			if note != "" {
				content.WriteString("\n\n" + note)
				if err := sink(clarify.Event{Type: clarify.EventToken, Text: "\n\n" + note}); err != nil {
					return err
				}
			}
			save.DoneReceived = true
			save.Model, save.Provider, save.Usage = ev.Model, ev.Provider, ev.Usage
		}
		return sink(ev)
	}
	runErr := c.Engine.AnswerFrom(ctx, question, passages, start, forward)
	save.Content = content.String()
	save.Citations = cites
	_ = c.Store.SaveAssistantMessage(context.WithoutCancel(ctx), save)
	return runErr
}

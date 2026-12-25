package research

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

// threadReader is the conversation read a compile needs. The store implements it; a
// service without it cannot compile rather than compiling from nothing.
type threadReader interface {
	GetConversation(ctx context.Context, owner string, id uuid.UUID) (store.ConversationDetail, error)
}

// compiledThread is what a compile reads out of a thread.
type compiledThread struct {
	detail store.ConversationDetail
	turns  []report.Turn
	// stale is false when the newest report turn is already a compile of every other
	// turn, so pressing the action again would append a copy of itself.
	stale bool
}

// Compile builds one report out of every report in the job's thread.
func (s *Service) Compile(ctx context.Context, owner string, id uuid.UUID) (report.Report, error) {
	job, err := s.ownJob(ctx, owner, id)
	if err != nil {
		return report.Report{}, err
	}
	thread, err := s.readThread(ctx, owner, job)
	if err != nil {
		return report.Report{}, err
	}
	if len(thread.turns) == 0 {
		return report.Report{}, ErrNothingToCompile
	}
	out := report.Combine(thread.turns)
	out.GeneratedAt = thread.detail.UpdatedAt
	return out, nil
}

// CompileIntoThread writes the combined report into the thread as a report turn.
func (s *Service) CompileIntoThread(ctx context.Context, owner string, id uuid.UUID) error {
	job, err := s.ownJob(ctx, owner, id)
	if err != nil {
		return err
	}
	if s.Conversations == nil {
		return ErrNothingToCompile
	}
	thread, err := s.readThread(ctx, owner, job)
	if err != nil {
		return err
	}
	if len(thread.turns) == 0 {
		return ErrNothingToCompile
	}
	if !thread.stale {
		return nil
	}
	conv, found := s.jobConversation(ctx, job.ID)
	if !found {
		return ErrNothingToCompile
	}
	combined := report.Combine(thread.turns)
	payload := s.compiledPayload(job, combined)
	citations := make([]store.StoredCitation, 0, len(combined.Sources))
	for _, src := range combined.Sources {
		citations = append(citations, store.StoredCitation{
			N: src.N, ChunkID: src.ChunkID, DocumentID: src.DocumentID,
			Title: src.Title, Kind: src.Kind, SourceName: src.SourceName,
			Authors: src.Authors, PublishedAt: src.PublishedAt, Quote: src.Quote,
			DeepLink: src.DeepLink, SourceLink: src.SourceLink, Locator: src.Locator,
			ReproducedWork: src.ReproducedWork, ReproducedAuthors: append([]string(nil), src.ReproducedAuthors...),
			Claim: src.Claim,
		})
	}
	_, err = s.Conversations.AppendResearchTurn(ctx, store.ResearchTurn{
		ConversationID: conv, Kind: store.MessageKindResearchReport,
		Content: reportContent(payload), Payload: payload, Citations: citations,
	})
	return err
}

// compiledPayload is the report turn for a combined document.
func (s *Service) compiledPayload(job store.ResearchJob, combined report.Report) reportPayload {
	payload := reportPayload{
		JobID: job.ID.String(), Compiled: true,
		Summary: combined.Summary, OpenQuestions: combined.OpenQuestions,
		Glossary: combined.Glossary,
		Partial:  combined.Partial, Unanswered: combined.Unanswered,
		Exports: map[string]string{
			"markdown": "/v1/research/" + job.ID.String() + "/compile.md",
			"html":     "/v1/research/" + job.ID.String() + "/compile.html",
			"epub":     "/v1/research/" + job.ID.String() + "/compile.epub",
		},
	}
	for _, section := range combined.Sections {
		entry := reportSectionPayload{Title: section.Title, Identity: section.ID, Kind: section.Kind, Lens: section.Lens}
		for _, block := range section.Blocks {
			entry.Blocks = append(entry.Blocks, reportBlockPayload{Text: block.Text, Footnotes: block.Footnotes})
		}
		payload.Sections = append(payload.Sections, entry)
	}
	for _, block := range combined.Synthesis {
		payload.Synthesis = append(payload.Synthesis, reportBlockPayload{Text: block.Text, Footnotes: block.Footnotes})
	}
	for _, c := range combined.Contradictions {
		payload.Contradictions = append(payload.Contradictions, contradictionPayload(c))
	}
	return payload
}

// readThread reads the thread's report turns as the models Combine merges.
//
// A compiled turn is skipped: it is made of the other turns, so including it would merge
// the thread with a copy of itself.
func (s *Service) readThread(ctx context.Context, owner string, job store.ResearchJob) (compiledThread, error) {
	reader, ok := s.Conversations.(threadReader)
	if !ok {
		return compiledThread{}, ErrNothingToCompile
	}
	conv, found := s.jobConversation(ctx, job.ID)
	if !found {
		return compiledThread{}, ErrNothingToCompile
	}
	detail, err := reader.GetConversation(ctx, owner, conv)
	if err != nil {
		return compiledThread{}, err
	}
	out := compiledThread{detail: detail}
	question := job.Question
	lastReportCompiled := false
	for _, message := range detail.Messages {
		if message.Role == "user" {
			if trimmed := strings.TrimSpace(message.Content); trimmed != "" {
				question = trimmed
			}
			continue
		}
		if message.Kind != store.MessageKindResearchReport || len(message.Payload) == 0 {
			continue
		}
		var payload reportPayload
		if err := json.Unmarshal(message.Payload, &payload); err != nil {
			continue
		}
		lastReportCompiled = payload.Compiled
		if payload.Compiled {
			continue
		}
		out.turns = append(out.turns, turnOf(question, payload, message.Citations))
	}
	out.stale = !lastReportCompiled
	return out, nil
}

// turnOf converts one stored report turn into the model the renderers take.
func turnOf(question string, payload reportPayload, citations []store.StoredCitation) report.Turn {
	turn := report.Turn{
		Question:      question,
		Summary:       payload.Summary,
		OpenQuestions: payload.OpenQuestions,
		Glossary:      payload.Glossary,
		Partial:       payload.Partial,
		Unanswered:    payload.Unanswered,
	}
	for _, section := range payload.Sections {
		blocks := make([]report.Block, 0, len(section.Blocks))
		for _, block := range section.Blocks {
			blocks = append(blocks, report.Block{Text: block.Text, Footnotes: block.Footnotes})
		}
		turn.Sections = append(turn.Sections, report.Section{
			ID: section.Identity, Kind: section.Kind, Title: section.Title, Lens: section.Lens, Blocks: blocks,
		})
	}
	for _, block := range payload.Synthesis {
		turn.Synthesis = append(turn.Synthesis, report.Block{Text: block.Text, Footnotes: block.Footnotes})
	}
	for _, c := range payload.Contradictions {
		turn.Contradictions = append(turn.Contradictions, report.Contradiction{
			ClaimA: c.ClaimA, EvidenceA: c.EvidenceA,
			ClaimB: c.ClaimB, EvidenceB: c.EvidenceB,
			ExtraA: c.ExtraA, ExtraB: c.ExtraB, Note: c.Note,
		})
	}
	for _, c := range citations {
		turn.Sources = append(turn.Sources, report.Source{
			ChunkID: c.ChunkID, DocumentID: c.DocumentID, Title: c.Title, Kind: c.Kind,
			Authors: c.Authors, SourceName: c.SourceName, PublishedAt: c.PublishedAt,
			DeepLink: c.DeepLink, SourceLink: c.SourceLink, Quote: c.Quote,
			Locator: c.Locator, N: c.N,
			ReproducedWork: c.ReproducedWork, ReproducedAuthors: append([]string(nil), c.ReproducedAuthors...),
			Claim: c.Claim,
		})
	}
	return turn
}

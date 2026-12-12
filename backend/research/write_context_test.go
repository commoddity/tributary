package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// TestWrite_givesTheWriterThePassageNotJustTheQuote is the regression for a measured defect.
func TestWrite_givesTheWriterThePassageNotJustTheQuote(t *testing.T) {
	const quote = "the narrow sentence the harvest kept"
	const passage = "the narrow sentence the harvest kept, and the rest of the argument around it"

	m := &recordingModel{}
	d := WriteDeps{
		Model:  m,
		Loader: prompts.Loader{},
		Store:  &fakeReportStore{rows: []store.EvidenceRow{{ChunkID: 7, Quote: quote, Title: "A Work"}}},
		PassageText: func(_ context.Context, chunkID int64) (string, bool) {
			if chunkID != 7 {
				return "", false
			}
			return passage, true
		},
	}
	if _, err := Write(context.Background(), store.ResearchJob{ID: uuid.New()}, Plan{}, 1, d); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.Contains(m.prompt, "the rest of the argument around it") {
		t.Fatalf("the writer was not given the surrounding passage:\n%s", m.prompt)
	}
}

// TestWrite_fallsBackToTheQuoteWhenThePassageIsMissing keeps the writer working when the chunk
// cannot be read: a job should not fail because one evidence row's text is unavailable.
func TestWrite_namesTheReportAContinuationExtends(t *testing.T) {
	m := &recordingModel{}
	d := WriteDeps{
		Model:  m,
		Loader: prompts.Loader{},
		Store:  &fakeReportStore{rows: []store.EvidenceRow{{ChunkID: 7, Quote: "a quote", Title: "A Work"}}},
		Continues: &report.Continuation{
			Question: "What happened to civil liberties in countries that adopted anti-terror laws for another conflict?",
		},
	}
	if _, err := Write(context.Background(), store.ResearchJob{ID: uuid.New()}, Plan{}, 1, d); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.Contains(m.prompt, "anti-terror laws") {
		t.Fatalf("the writer prompt omitted the parent question:\n%s", m.prompt)
	}
	if !strings.Contains(m.prompt, "continues an earlier one") {
		t.Fatalf("the writer prompt did not say it continues a report:\n%s", m.prompt)
	}
}

func TestWrite_fallsBackToTheQuoteWhenThePassageIsMissing(t *testing.T) {
	const quote = "the narrow sentence the harvest kept"
	m := &recordingModel{}
	d := WriteDeps{
		Model:  m,
		Loader: prompts.Loader{},
		Store:  &fakeReportStore{rows: []store.EvidenceRow{{ChunkID: 7, Quote: quote, Title: "A Work"}}},
		PassageText: func(context.Context, int64) (string, bool) {
			return "", false
		},
	}
	if _, err := Write(context.Background(), store.ResearchJob{ID: uuid.New()}, Plan{}, 1, d); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !strings.Contains(m.prompt, quote) {
		t.Fatalf("the stored quote was not used as a fallback:\n%s", m.prompt)
	}
}

// recordingModel captures the prompt it was sent and returns an unusable draft, so a test can
// assert what the writer was shown without depending on the draft parser.
type recordingModel struct{ prompt string }

func (m *recordingModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	for _, msg := range req.Messages {
		m.prompt += msg.Content
	}
	return model.GenerateResponse{Text: `{"summary":"","sections":[],"open_questions":[]}`}, nil
}

func (m *recordingModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// fakeReportStore returns fixed evidence and records nothing.
type fakeReportStore struct{ rows []store.EvidenceRow }

func (s *fakeReportStore) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return s.rows, nil
}

func (s *fakeReportStore) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (s *fakeReportStore) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return report.Report{}, nil
}

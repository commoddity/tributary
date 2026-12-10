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
//
// A harvest stores the sentence a sub-question relied on: 174 characters on average. The chunk
// it came from averaged 1,896. The writer was given only the stored quote, so it wrote claims
// about a wider argument it had never seen, and in a judged run of eight reports faithfulness,
// citation precision and section fidelity failed on all eight because the cited sentence did
// not contain the claim it was attached to.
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

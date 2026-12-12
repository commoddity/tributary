package api_test

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

// memChatStore is the conversation fake the api tests share. It implements both the
// handler's conversation persistence and the clarifier's report read, so one fake
// covers the route and the write it triggers.
type memChatStore struct {
	mu    sync.Mutex
	convs map[uuid.UUID]store.ConversationDetail
	// highestCitation is what HighestCitationNumber reports, so a test can start
	// a conversation mid-numbering.
	highestCitation int
	// report is what LatestReport returns for any job.
	report report.Report
	// noReport makes LatestReport report a missing report.
	noReport bool
	// jobOwner is the subject GetResearchJob reports; empty means no such job.
	jobOwner string
}

func newMemChatStore() *memChatStore {
	return &memChatStore{convs: map[uuid.UUID]store.ConversationDetail{}}
}

// newClarifyStore is a thread with one finished report, which is what a clarification
// needs: a cited document to be confined to and a conversation to write into.
func newClarifyStore() *memChatStore {
	st := newMemChatStore()
	cid := uuid.New()
	st.convs[cid] = store.ConversationDetail{
		ConversationSummary: store.ConversationSummary{ID: cid},
	}
	st.report = report.Report{Sources: []report.Source{{DocumentID: 1, ChunkID: 10, Title: "Doc"}}}
	// The dev token's subject, so the ownership check the route performs passes.
	st.jobOwner = "dev"
	return st
}

func (m *memChatStore) BeginChatTurn(_ context.Context, _ string, convID *uuid.UUID, _ string) (store.ChatTurn, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var cid uuid.UUID
	if convID == nil {
		cid = uuid.New()
		m.convs[cid] = store.ConversationDetail{
			ConversationSummary: store.ConversationSummary{ID: cid, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		}
	} else {
		if _, ok := m.convs[*convID]; !ok {
			return store.ChatTurn{}, store.ErrConversationNotFound
		}
		cid = *convID
	}
	return store.ChatTurn{ConversationID: cid, UserMessageID: uuid.New(), AssistantMessageID: uuid.New()}, nil
}

func (m *memChatStore) SaveAssistantMessage(context.Context, store.AssistantSave) error { return nil }

func (m *memChatStore) ListConversations(_ context.Context, _ string, limit int) ([]store.ConversationSummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]store.ConversationSummary, 0, len(m.convs))
	for _, c := range m.convs {
		out = append(out, c.ConversationSummary)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *memChatStore) GetConversation(_ context.Context, _ string, id uuid.UUID) (store.ConversationDetail, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.convs[id]
	if !ok {
		return store.ConversationDetail{}, store.ErrConversationNotFound
	}
	return d, nil
}

func (m *memChatStore) SetConversationArchived(_ context.Context, _ string, id uuid.UUID, archived bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.convs[id]
	if !ok {
		return store.ErrConversationNotFound
	}
	d.Archived = archived
	m.convs[id] = d
	return nil
}

func (m *memChatStore) DeleteConversation(_ context.Context, _ string, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.convs[id]; !ok {
		return store.ErrConversationNotFound
	}
	delete(m.convs, id)
	return nil
}

// HighestCitationNumber reports the highest number this fake has stored, so a
// test can prove a second answer continues the conversation's numbering.
func (m *memChatStore) HighestCitationNumber(_ context.Context, _ uuid.UUID) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.highestCitation, nil
}

// LatestReport is the report a clarification reads. A test sets it to the sources a
// clarification must be confined to.
func (m *memChatStore) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.noReport {
		return report.Report{}, store.ErrReportNotFound
	}
	return m.report, nil
}

// GetResearchJob is the ownership check the clarify route performs. The fake reports
// the owner a test set, so a cross-owner case can be exercised.
func (m *memChatStore) GetResearchJob(context.Context, uuid.UUID) (store.ResearchJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.jobOwner == "" {
		return store.ResearchJob{}, store.ErrResearchJobNotFound
	}
	return store.ResearchJob{Owner: m.jobOwner, State: "done"}, nil
}

// ResearchJobConversation returns the one conversation a test set up, so a
// clarification has a thread without the test creating one for every case.
func (m *memChatStore) ResearchJobConversation(_ context.Context, _ uuid.UUID) (uuid.UUID, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.convs {
		return id, true
	}
	return uuid.Nil, false
}

// captureChatStore records the assistant save, so a test can assert the citations a
// reload would show.
type captureChatStore struct {
	memChatStore
	last      store.AssistantSave
	citations int
}

func (m *captureChatStore) SaveAssistantMessage(_ context.Context, in store.AssistantSave) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.last = in
	m.citations = len(in.Citations)
	return nil
}

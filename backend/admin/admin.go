// Package admin serves the operator screen: list users with their usage, invite
// a user, change roles and limits, and read or change the instance cap.
package admin

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sort"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/logx"
)

// UserDirectory lists auth-server users and roles. Declared here because this
// package is the consumer (go.mdc: consumers declare role-named interfaces).
type UserDirectory interface {
	ListUsers(ctx context.Context) ([]identity.User, error)
	ListRoles(ctx context.Context) ([]identity.Role, error)
	// RoleMembers returns each role's member ids, one call per role.
	RoleMembers(ctx context.Context, roleIDs []string) (map[string][]string, error)
}

// UsageReader reads the ledger figures the screen shows.
type UsageReader interface {
	DailyCountsBySubject(ctx context.Context, since time.Time) (map[string]int, error)
	MonthlySpend(ctx context.Context, since time.Time, subject string) (float64, error)
	OutstandingReservations(ctx context.Context, since time.Time, subject string) (float64, error)
	MonthlySpendBySubject(ctx context.Context, since time.Time) (map[string]float64, error)
	OutstandingReservationsBySubject(ctx context.Context, since time.Time) (map[string]float64, error)
	Settings(ctx context.Context) (UsageSettings, error)
}

// UsageSettings is the instance-wide settings the admin screen reads.
type UsageSettings struct {
	DailyQuick     int      `json:"daily_quick"`
	DailyResearch  int      `json:"daily_research"`
	MonthlyCapUSD  float64  `json:"monthly_cap_usd"`
	ChatProvider   string   `json:"chat_provider,omitempty"`
	ChatModel      string   `json:"chat_model,omitempty"`
	ChatFallback   string   `json:"chat_fallback,omitempty"`
	ChatChoices    []string `json:"chat_choices,omitempty"`
	ChatRouting    string   `json:"chat_routing,omitempty"`
	RoutingChoices []string `json:"routing_choices,omitempty"`
	ChatKeyLast4   string   `json:"chat_key_last4,omitempty"`
}

// SettingsAdapter adapts *store.Store to UsageReader. The store's own settings
// type differs, so this keeps the consumer interface narrow.
type SettingsAdapter struct{ Store *store.Store }

func (a SettingsAdapter) DailyCountsBySubject(ctx context.Context, since time.Time) (map[string]int, error) {
	return a.Store.DailyCountsBySubject(ctx, since)
}

func (a SettingsAdapter) MonthlySpend(ctx context.Context, since time.Time, subject string) (float64, error) {
	return a.Store.MonthlySpend(ctx, since, subject)
}

func (a SettingsAdapter) OutstandingReservations(ctx context.Context, since time.Time, subject string) (float64, error) {
	return a.Store.OutstandingReservations(ctx, since, subject)
}

func (a SettingsAdapter) MonthlySpendBySubject(ctx context.Context, since time.Time) (map[string]float64, error) {
	return a.Store.MonthlySpendBySubject(ctx, since)
}

func (a SettingsAdapter) OutstandingReservationsBySubject(ctx context.Context, since time.Time) (map[string]float64, error) {
	return a.Store.OutstandingReservationsBySubject(ctx, since)
}

func (a SettingsAdapter) SaveSettings(ctx context.Context, s UsageSettings) error {
	return a.Store.SaveSettings(ctx, store.UsageSettings{
		DailyQuick: s.DailyQuick, DailyResearch: s.DailyResearch, MonthlyCapUSD: s.MonthlyCapUSD,
	})
}

func (a SettingsAdapter) Settings(ctx context.Context) (UsageSettings, error) {
	s, err := a.Store.Settings(ctx)
	if err != nil {
		return UsageSettings{}, err
	}
	return UsageSettings{
		DailyQuick: s.DailyQuick, DailyResearch: s.DailyResearch, MonthlyCapUSD: s.MonthlyCapUSD,
	}, nil
}

// Deps wires the admin handlers.
type Deps struct {
	Directory UserDirectory
	Usage     UsageReader
	Keys      ProviderKeyReader
	Chat      ChatChainControl
	Balance   BalanceReader
	Balances  BalanceStore
	Reveal    KeyRevealer
	Instance  InstanceBalance
	Pricing   PricingReader
	Log       *slog.Logger
}

type handler struct {
	deps Deps
	log  *slog.Logger
}

// ReadHandlers are the admin read routes, bound by the router.
type ReadHandlers struct {
	ListUsers      http.Handler
	GetSettings    http.Handler
	GetSpend       http.Handler
	GetUserBalance http.Handler
	GetBalance     http.Handler
	GetPricing     http.Handler
	GetUserPricing http.Handler
}

// NewRead builds the admin read handlers. Every route requires admin:manage.
func NewRead(d Deps) ReadHandlers {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	h := &handler{deps: d, log: logx.WithComponent(d.Log.Handler(), "admin")}
	return ReadHandlers{
		ListUsers:      http.HandlerFunc(h.listUsers),
		GetSettings:    http.HandlerFunc(h.getSettings),
		GetSpend:       http.HandlerFunc(h.getSpend),
		GetUserBalance: http.HandlerFunc(h.getUserBalance),
		GetBalance:     http.HandlerFunc(h.getInstanceBalance),
		GetPricing:     http.HandlerFunc(h.getPricing),
		GetUserPricing: http.HandlerFunc(h.getUserPricing),
	}
}

// userRow is one row of the users table.
type userRow struct {
	ID              string `json:"id"`
	Email           string `json:"email"`
	EmailVerified   bool   `json:"email_verified"`
	Blocked         bool   `json:"blocked"`
	Role            string `json:"role"`
	DailyQuickUsed  int    `json:"daily_quick_used"`
	DailyQuickLimit int    `json:"daily_quick_limit"`
	// Override reports whether the limit came from app_metadata rather than the
	// instance default, so the screen can show which is which.
	Override              bool         `json:"limit_is_override"`
	DailyResearchLimit    int          `json:"daily_research_limit"`
	DailyResearchOverride bool         `json:"daily_research_override"`
	Key                   *keyMetaJSON `json:"key"`
	SpendUSD              float64      `json:"spend_usd"`
	BalanceUSD            *float64     `json:"balance_usd,omitempty"`
	BalanceNote           string       `json:"balance_note,omitempty"`
}

func (h *handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.deps.Directory.ListUsers(r.Context())
	if err != nil {
		h.providerError(w, r, "list_users", err)
		return
	}
	roles, err := h.deps.Directory.ListRoles(r.Context())
	if err != nil {
		h.providerError(w, r, "list_roles", err)
		return
	}
	roleName := map[string]string{}
	roleIDs := make([]string, 0, len(roles))
	for _, role := range roles {
		roleName[role.ID] = role.Name
		roleIDs = append(roleIDs, role.ID)
	}
	members, err := h.deps.Directory.RoleMembers(r.Context(), roleIDs)
	if err != nil {
		h.providerError(w, r, "role_members", err)
		return
	}
	subjectRole := map[string]string{}
	for _, id := range roleIDs {
		for _, subject := range members[id] {
			if _, seen := subjectRole[subject]; !seen {
				subjectRole[subject] = roleName[id]
			}
		}
	}
	settings, err := h.deps.Usage.Settings(r.Context())
	if err != nil {
		h.internalError(w, r, "settings", err)
		return
	}
	counts, err := h.deps.Usage.DailyCountsBySubject(r.Context(), startOfUTCDay(time.Now()))
	if err != nil {
		h.internalError(w, r, "daily_counts", err)
		return
	}
	month := startOfUTCMonth(time.Now())
	spendBySubject, err := h.deps.Usage.MonthlySpendBySubject(r.Context(), month)
	if err != nil {
		h.internalError(w, r, "spend_by_subject", err)
		return
	}

	subjects := make([]string, 0, len(users))
	for _, u := range users {
		subjects = append(subjects, u.ID)
	}
	var keyMetas map[string]store.ProviderKeyMeta
	if h.deps.Keys != nil {
		keyMetas, err = h.deps.Keys.ListProviderKeyMeta(r.Context(), subjects)
		if err != nil {
			h.internalError(w, r, "provider_keys", err)
			return
		}
	}
	stored, err := h.storedBalances(r, subjects)
	if err != nil {
		h.internalError(w, r, "balances", err)
		return
	}
	rows := make([]userRow, 0, len(users))
	for _, u := range users {
		limit := u.Limits.DailyQuick
		override := limit > 0
		if !override {
			limit = settings.DailyQuick
		}
		researchLimit := u.Limits.DailyResearch
		researchOverride := researchLimit > 0
		if !researchOverride {
			researchLimit = settings.DailyResearch
		}
		var key *keyMetaJSON
		if meta, ok := keyMetas[u.ID]; ok {
			key = &keyMetaJSON{Provider: meta.Provider, Label: meta.Label, Last4: meta.Last4}
		}
		rows = append(rows, userRow{
			ID: u.ID, Email: u.Email, EmailVerified: u.EmailVerified, Blocked: u.Blocked,
			Role:                  subjectRole[u.ID],
			DailyQuickUsed:        counts[u.ID],
			DailyQuickLimit:       limit,
			Override:              override,
			DailyResearchLimit:    researchLimit,
			DailyResearchOverride: researchOverride,
			Key:                   key,
			SpendUSD:              spendBySubject[u.ID],
			BalanceUSD:            stored[u.ID].balance,
			BalanceNote:           stored[u.ID].note,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Email < rows[j].Email })

	writeJSON(w, http.StatusOK, map[string]any{"users": rows})
}

func (h *handler) getSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.deps.Usage.Settings(r.Context())
	if err != nil {
		h.internalError(w, r, "settings", err)
		return
	}
	writeJSON(w, http.StatusOK, withChatSettings(settings, h.deps.Chat))
}

func withChatSettings(s UsageSettings, chat ChatChainControl) UsageSettings {
	if chat == nil {
		return s
	}
	provider, model := chat.ChatHead()
	models := chat.ChatModels()
	s.ChatProvider = provider
	s.ChatModel = model
	if len(models) > 1 {
		s.ChatFallback = models[1]
	}
	s.ChatChoices = chat.PricedChatModels()
	if strategy, ok := chat.Routing(); ok {
		s.ChatRouting = strategy
		s.RoutingChoices = chat.RoutingChoices()
	}
	s.ChatKeyLast4 = chat.KeyLast4()
	return s
}

type spendRow struct {
	SpendUSD       float64 `json:"spend_usd"`
	OutstandingUSD float64 `json:"outstanding_usd"`
}

func (h *handler) getSpend(w http.ResponseWriter, r *http.Request) {
	month := startOfUTCMonth(time.Now())
	spendBy, err := h.deps.Usage.MonthlySpendBySubject(r.Context(), month)
	if err != nil {
		h.internalError(w, r, "spend", err)
		return
	}
	outBy, err := h.deps.Usage.OutstandingReservationsBySubject(r.Context(), month)
	if err != nil {
		h.internalError(w, r, "outstanding", err)
		return
	}
	settings, err := h.deps.Usage.Settings(r.Context())
	if err != nil {
		h.internalError(w, r, "settings", err)
		return
	}
	subjects := map[string]spendRow{}
	totalSpend, totalOut := 0.0, 0.0
	for subject, v := range spendBy {
		subjects[subject] = spendRow{SpendUSD: v, OutstandingUSD: outBy[subject]}
	}
	for subject, v := range outBy {
		if _, ok := subjects[subject]; !ok {
			subjects[subject] = spendRow{OutstandingUSD: v}
		}
	}
	for _, v := range subjects {
		totalSpend += v.SpendUSD
		totalOut += v.OutstandingUSD
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"spend_usd": totalSpend, "outstanding_usd": totalOut,
		"cap_usd": settings.MonthlyCapUSD, "subjects": subjects,
	})
}

func (h *handler) providerError(w http.ResponseWriter, r *http.Request, op string, err error) {
	h.log.ErrorContext(r.Context(), "admin", "outcome", "error", "operation", op,
		"error_class", "identity")
	writeError(w, http.StatusBadGateway, "identity_unavailable", "the identity provider is unavailable")
}

func (h *handler) internalError(w http.ResponseWriter, r *http.Request, op string, err error) {
	h.log.ErrorContext(r.Context(), "admin", "outcome", "error", "operation", op, "error_class", "internal")
	writeError(w, http.StatusInternalServerError, "internal", "internal error")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"error": code, "message": message})
}

func startOfUTCDay(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

func startOfUTCMonth(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), 1, 0, 0, 0, 0, time.UTC)
}

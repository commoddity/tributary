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

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/identity"
	"github.com/commoddity/tributary/internal/logx"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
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
	MonthlySpend(ctx context.Context, since time.Time) (float64, error)
	OutstandingReservations(ctx context.Context, since time.Time) (float64, error)
	Settings(ctx context.Context) (UsageSettings, error)
}

// UsageSettings is the instance-wide settings the admin screen reads.
type UsageSettings struct {
	DailyQuick    int     `json:"daily_quick"`
	DailyResearch int     `json:"daily_research"`
	MonthlyCapUSD float64 `json:"monthly_cap_usd"`
}

// SettingsAdapter adapts *store.Store to UsageReader. The store's own settings
// type differs, so this keeps the consumer interface narrow.
type SettingsAdapter struct{ Store *store.Store }

func (a SettingsAdapter) DailyCountsBySubject(ctx context.Context, since time.Time) (map[string]int, error) {
	return a.Store.DailyCountsBySubject(ctx, since)
}

func (a SettingsAdapter) MonthlySpend(ctx context.Context, since time.Time) (float64, error) {
	return a.Store.MonthlySpend(ctx, since, "")
}

func (a SettingsAdapter) OutstandingReservations(ctx context.Context, since time.Time) (float64, error) {
	return a.Store.OutstandingReservations(ctx, since)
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
	Log       *slog.Logger
}

type handler struct {
	deps Deps
	log  *slog.Logger
}

// Register mounts the admin read routes. Every one requires admin:manage.
func Register(srv *server.Server, d Deps) {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	h := &handler{deps: d, log: logx.WithComponent(d.Log.Handler(), "admin")}
	srv.Handle("GET /v1/admin/users", auth.AdminManage, http.HandlerFunc(h.listUsers))
	srv.Handle("GET /v1/admin/settings", auth.AdminManage, http.HandlerFunc(h.getSettings))
	srv.Handle("GET /v1/admin/spend", auth.AdminManage, http.HandlerFunc(h.getSpend))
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
	Override bool `json:"limit_is_override"`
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
	// subject -> role name. A user in two roles shows the first by role name
	// order; the closed role set makes that deterministic.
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
	// One grouped query for every subject: the list must never become N+1.
	counts, err := h.deps.Usage.DailyCountsBySubject(r.Context(), startOfUTCDay(time.Now()))
	if err != nil {
		h.internalError(w, r, "daily_counts", err)
		return
	}

	rows := make([]userRow, 0, len(users))
	for _, u := range users {
		limit := u.Limits.DailyQuick
		override := limit > 0
		if !override {
			limit = settings.DailyQuick
		}
		rows = append(rows, userRow{
			ID: u.ID, Email: u.Email, EmailVerified: u.EmailVerified, Blocked: u.Blocked,
			Role:            subjectRole[u.ID],
			DailyQuickUsed:  counts[u.ID],
			DailyQuickLimit: limit,
			Override:        override,
		})
	}
	// Stable order: by email, so the table does not reshuffle between loads.
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Email < rows[j].Email })

	writeJSON(w, http.StatusOK, map[string]any{"users": rows})
}

func (h *handler) getSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.deps.Usage.Settings(r.Context())
	if err != nil {
		h.internalError(w, r, "settings", err)
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (h *handler) getSpend(w http.ResponseWriter, r *http.Request) {
	month := startOfUTCMonth(time.Now())
	spend, err := h.deps.Usage.MonthlySpend(r.Context(), month)
	if err != nil {
		h.internalError(w, r, "spend", err)
		return
	}
	outstanding, err := h.deps.Usage.OutstandingReservations(r.Context(), month)
	if err != nil {
		h.internalError(w, r, "outstanding", err)
		return
	}
	settings, err := h.deps.Usage.Settings(r.Context())
	if err != nil {
		h.internalError(w, r, "settings", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"spend_usd": spend, "outstanding_usd": outstanding, "cap_usd": settings.MonthlyCapUSD,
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

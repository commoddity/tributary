package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/logx"
)

// Bounds for the values an admin may set. Zero means unlimited; the ceilings
// stop a typo from turning into an absurd limit.
const (
	maxDailyQuick    = 10_000
	maxDailyResearch = 1000
	maxMonthlyCapUSD = 100_000
	maxEmailBytes    = 320
)

// UserWriter mutates auth-server users.
type UserWriter interface {
	CreateUser(ctx context.Context, email, connection string, limits identity.Limits) (string, error)
	SetRoles(ctx context.Context, userID string, roleIDs []string) error
	UpdateLimits(ctx context.Context, userID string, limits identity.Limits) error
	PasswordChangeTicket(ctx context.Context, userID, resultURL string) (string, error)
}

// OverrideInvalidator drops a subject's cached limits so a write takes effect on
// the next request.
type OverrideInvalidator interface {
	Invalidate(subject string)
}

// SettingsWriter reads and persists the instance settings.
type SettingsWriter interface {
	Settings(ctx context.Context) (UsageSettings, error)
	SaveSettings(ctx context.Context, s UsageSettings) error
}

// WriteDeps wires the admin write handlers.
type WriteDeps struct {
	Writer    UserWriter
	Overrides OverrideInvalidator
	Settings  SettingsWriter
	Chat      ChatChainControl
	// Roles is the closed role set the screen may assign.
	Roles []identity.Role
	// Connection is the auth-server connection new users are created on.
	Connection string
	// ResultURL is where the password-change ticket sends the invitee.
	ResultURL string
	Keys      ProviderKeyStore
	// Providers resolves a provider row so a saved key can be proven against its
	// balance endpoint. Nil skips the check and stores the key unverified.
	Providers ProviderRows
	Log       *slog.Logger
}

// ProviderRow is one configured provider, as the key check needs it.
type ProviderRow struct {
	Kind    string
	BaseURL string
}

// ProviderRows resolves a provider name to its row.
type ProviderRows interface {
	Provider(name string) (ProviderRow, bool)
}

type writeHandler struct {
	deps WriteDeps
	log  *slog.Logger
}

// WriteHandlers are the admin mutation routes, bound by the router.
type WriteHandlers struct {
	Invite    http.Handler
	SetRoles  http.Handler
	SetLimits http.Handler
	SetKey    http.Handler
	Save      http.Handler
}

// NewWrites builds the admin mutation handlers. Every route requires
// admin:manage. These change state in the auth server, so each writes one audit
// line and none is idempotent by accident.
func NewWrites(d WriteDeps) WriteHandlers {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	if d.Connection == "" {
		d.Connection = "Username-Password-Authentication"
	}
	h := &writeHandler{deps: d, log: logx.WithComponent(d.Log.Handler(), "admin")}
	return WriteHandlers{
		Invite:    http.HandlerFunc(h.inviteUser),
		SetRoles:  http.HandlerFunc(h.setRoles),
		SetLimits: http.HandlerFunc(h.setLimits),
		SetKey:    http.HandlerFunc(h.setKey),
		Save:      http.HandlerFunc(h.saveSettings),
	}
}

// inviteUser creates the user, assigns the role and returns a password-change
// ticket the operator sends. Tributary sends no email itself.
func (h *writeHandler) inviteUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
		Role  string `json:"role"`
		Key   string `json:"key"`
		Label string `json:"label"`
	}
	if err := decode(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be JSON")
		return
	}
	email := strings.TrimSpace(body.Email)
	if !validEmail(email) {
		writeError(w, http.StatusBadRequest, "invalid_email", "email is not valid")
		return
	}
	roleID, ok := h.roleID(body.Role)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_role", "role is not one this instance assigns")
		return
	}
	label := ""
	if body.Key != "" {
		if valid, message := h.validKey(defaultKeyProvider, body.Key); !valid {
			writeError(w, http.StatusBadRequest, "invalid_key", message)
			return
		}
		if label, ok = normalizeKeyLabel(body.Label); !ok {
			writeError(w, http.StatusBadRequest, "invalid_label", "label is too long")
			return
		}
	}

	id, err := h.deps.Writer.CreateUser(r.Context(), email, h.deps.Connection, identity.Limits{})
	if err != nil {
		h.writeError(w, r, "create_user", "invite user", err)
		return
	}
	if err := h.deps.Writer.SetRoles(r.Context(), id, []string{roleID}); err != nil {
		h.writeError(w, r, "set_roles", "invite user", err)
		return
	}
	if body.Key != "" && !h.storeProviderKey(w, r, id, defaultKeyProvider, label, body.Key) {
		return
	}
	ticket, err := h.deps.Writer.PasswordChangeTicket(r.Context(), id, h.deps.ResultURL)
	if err != nil {
		h.writeError(w, r, "ticket", "invite user", err)
		return
	}
	h.audit(r, "invite_user", id, "ok")
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "ticket": ticket})
}

// setRoles replaces one user's role. An admin may not change their own, which
// is what prevents the instance locking itself out.
func (h *writeHandler) setRoles(w http.ResponseWriter, r *http.Request) {
	target := r.PathValue("id")
	actor, ok := auth.IdentityFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing identity")
		return
	}
	if target == actor.Subject {
		h.audit(r, "set_roles", target, "refused_self")
		writeError(w, http.StatusForbidden, "cannot_change_own_role", "an admin cannot change their own role")
		return
	}
	var body struct {
		Role string `json:"role"`
	}
	if err := decode(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be JSON")
		return
	}
	roleID, ok := h.roleID(body.Role)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_role", "role is not one this instance assigns")
		return
	}
	if err := h.deps.Writer.SetRoles(r.Context(), target, []string{roleID}); err != nil {
		h.writeError(w, r, "set_roles", "set roles", err)
		return
	}
	h.audit(r, "set_roles", target, "ok")
	w.WriteHeader(http.StatusNoContent)
}

// setLimits writes app_metadata.tributary and drops the cached limits so the
// next request uses the new value.
func (h *writeHandler) setLimits(w http.ResponseWriter, r *http.Request) {
	target := r.PathValue("id")
	var body struct {
		DailyQuick    *int `json:"daily_quick"`
		DailyResearch *int `json:"daily_research"`
	}
	if err := decode(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be JSON")
		return
	}
	limits := identity.Limits{}
	if body.DailyQuick != nil {
		if *body.DailyQuick < 0 || *body.DailyQuick > maxDailyQuick {
			writeError(w, http.StatusBadRequest, "invalid_limits", "daily_quick is out of range")
			return
		}
		limits.DailyQuick = *body.DailyQuick
	}
	if body.DailyResearch != nil {
		if *body.DailyResearch < 0 || *body.DailyResearch > maxDailyResearch {
			writeError(w, http.StatusBadRequest, "invalid_limits", "daily_research is out of range")
			return
		}
		limits.DailyResearch = *body.DailyResearch
	}
	if err := h.deps.Writer.UpdateLimits(r.Context(), target, limits); err != nil {
		h.writeError(w, r, "update_limits", "set limits", err)
		return
	}
	if h.deps.Overrides != nil {
		h.deps.Overrides.Invalidate(target)
	}
	h.audit(r, "set_limits", target, "ok")
	w.WriteHeader(http.StatusNoContent)
}

// saveSettings writes the instance-wide settings. The limiter's short cache
// picks the change up without a restart.
func (h *writeHandler) saveSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DailyQuick    *int     `json:"daily_quick"`
		DailyResearch *int     `json:"daily_research"`
		MonthlyCapUSD *float64 `json:"monthly_cap_usd"`
		ChatModel     *string  `json:"chat_model"`
		ChatRouting   *string  `json:"chat_routing"`
		ChatKey       *string  `json:"chat_key"`
		ChatProvider  *string  `json:"chat_provider"`
		ChatFallback  *string  `json:"chat_fallback"`
		ChatChoices   []string `json:"chat_choices"`
	}
	if err := decode(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_body", "body must be JSON")
		return
	}
	settings, err := h.deps.Settings.Settings(r.Context())
	if err != nil {
		h.writeError(w, r, "read_settings", "save settings", err)
		return
	}
	if body.DailyQuick != nil {
		if *body.DailyQuick < 0 || *body.DailyQuick > maxDailyQuick {
			writeError(w, http.StatusBadRequest, "invalid_settings", "daily_quick is out of range")
			return
		}
		settings.DailyQuick = *body.DailyQuick
	}
	if body.DailyResearch != nil {
		if *body.DailyResearch < 0 || *body.DailyResearch > maxDailyResearch {
			writeError(w, http.StatusBadRequest, "invalid_settings", "daily_research is out of range")
			return
		}
		settings.DailyResearch = *body.DailyResearch
	}
	if body.MonthlyCapUSD != nil {
		if *body.MonthlyCapUSD < 0 || *body.MonthlyCapUSD > maxMonthlyCapUSD {
			writeError(w, http.StatusBadRequest, "invalid_settings", "monthly_cap_usd is out of range")
			return
		}
		settings.MonthlyCapUSD = *body.MonthlyCapUSD
	}
	if body.ChatModel != nil && h.deps.Chat != nil {
		if err := h.deps.Chat.SetChatModel(*body.ChatModel); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_chat_model", fmt.Sprintf("%v", err))
			return
		}
	}
	if body.ChatRouting != nil && h.deps.Chat != nil {
		choices := h.deps.Chat.RoutingChoices()
		if len(choices) == 0 {
			writeError(w, http.StatusBadRequest, "invalid_routing",
				"the primary provider is not a router, so it has no strategy")
			return
		}
		if !containsFold(choices, *body.ChatRouting) {
			writeError(w, http.StatusBadRequest, "invalid_routing",
				"use one of: "+strings.Join(choices, ", "))
			return
		}
		if err := h.deps.Chat.SetRouting(r.Context(), *body.ChatRouting); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_routing", fmt.Sprintf("%v", err))
			return
		}
	}
	if body.ChatKey != nil && h.deps.Chat != nil {
		raw := strings.TrimSpace(*body.ChatKey)
		provider, _ := h.deps.Chat.ChatHead()
		if ok, message := h.validKey(provider, raw); !ok {
			writeError(w, http.StatusBadRequest, "invalid_chat_key", message)
			return
		}
		if err := h.deps.Chat.SetInstanceKey(r.Context(), raw); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_chat_key", fmt.Sprintf("%v", err))
			return
		}
	}
	if err := h.deps.Settings.SaveSettings(r.Context(), settings); err != nil {
		h.writeError(w, r, "save_settings", "save settings", err)
		return
	}
	h.audit(r, "save_settings", "", "ok")
	w.WriteHeader(http.StatusNoContent)
}

// roleID maps a role name to its auth-server id. Only the closed set is
// accepted, so a typo cannot assign a role Tributary does not understand.
func (h *writeHandler) roleID(name string) (string, bool) {
	for _, role := range h.deps.Roles {
		if role.Name == name {
			return role.ID, true
		}
	}
	return "", false
}

func (h *writeHandler) writeError(w http.ResponseWriter, r *http.Request, op, action string, err error) {
	switch {
	case errors.Is(err, identity.ErrManagementConflict):
		h.audit(r, action, "", "conflict")
		writeError(w, http.StatusConflict, "user_exists", "a user with that email already exists")
	case errors.Is(err, identity.ErrManagementRejected):
		h.audit(r, action, "", "invalid")
		writeError(w, http.StatusBadRequest, "invalid_request", "the identity provider refused the request")
	default:
		h.log.ErrorContext(r.Context(), "admin", "outcome", "error", "operation", op,
			"error_class", "identity")
		h.audit(r, action, "", "error")
		writeError(w, http.StatusBadGateway, "identity_unavailable", "the identity provider is unavailable")
	}
}

// audit writes one line per admin mutation. The target is a user id, never an
// email, and no token or ticket value is logged.
func (h *writeHandler) audit(r *http.Request, action, target, outcome string) {
	actor := ""
	if id, ok := auth.IdentityFromContext(r.Context()); ok {
		actor = id.Subject
	}
	h.log.InfoContext(r.Context(), "admin", "action", action, "actor", actor,
		"target", target, "outcome", outcome)
}

func decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16_384))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func validEmail(s string) bool {
	if s == "" || len(s) > maxEmailBytes {
		return false
	}
	at := strings.LastIndex(s, "@")
	if at <= 0 || at == len(s)-1 {
		return false
	}
	domain := s[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return false
	}
	return !strings.ContainsAny(s, " \t\r\n")
}

package store

import "errors"

// ErrUnavailable reports that the database could not be reached.
var ErrUnavailable = errors.New("store: database unavailable")

// ErrSessionNotFound reports a session id that has no row.
var ErrSessionNotFound = errors.New("store: session not found")

// ErrConversationNotFound reports a missing conversation for the owner.
var ErrConversationNotFound = errors.New("store: conversation not found")

// ErrResearchJobNotFound is a missing research job.
var ErrResearchJobNotFound = errors.New("store: research job not found")

var ErrResearchLeaseLost = errors.New("store: research lease lost")

// ErrStalePlan means the plan changed since the caller read it.
var ErrStalePlan = errors.New("store: research plan is stale")

// ErrWrongState means the job is not in a state that accepts this write.
var ErrWrongState = errors.New("store: research job is in the wrong state")

// ErrReportNotFound is a job with no stored report.
var ErrReportNotFound = errors.New("store: research report not found")

// ErrProviderKeyNotFound reports that a subject has no stored key for a provider.
var ErrProviderKeyNotFound = errors.New("store: provider key not found")

// ErrBrandingNotFound reports that the instance has no uploaded logo.
var ErrBrandingNotFound = errors.New("store: instance branding not found")

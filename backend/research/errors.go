package research

import "errors"

// ErrNotFound is a missing job or a job owned by someone else.
var ErrNotFound = errors.New("research: job not found")

// ErrPlanInvalid means the model did not produce a valid plan. The job stays in planning.
var ErrPlanInvalid = errors.New("research: plan invalid")

// ErrNotFollowable means the job is not finished, so it has no report to continue.
var ErrNotFollowable = errors.New("research: this job cannot be continued")

// ErrTransition is a forbidden move. The text names the two states.
var ErrTransition = errors.New("research: forbidden transition")

// ErrReviewCap is a third reviewing → harvesting move.
var ErrReviewCap = errors.New("research: review round cap")

// ErrNothingToCompile means the thread has no report yet.
var ErrNothingToCompile = errors.New("research: this thread has no report to compile")

// ErrNoInlineCitations means the model wrote an argument without saying which
// passage each claim rests on.
var ErrNoInlineCitations = errors.New("research: citations were not placed in the prose")

// ErrPlanOffTopic means a follow-up's plan replaced the report's subject.
var ErrPlanOffTopic = errors.New("research: plan_off_topic")

// ErrDebugUnavailable means the service has no store a bundle can be read from.
var ErrDebugUnavailable = errors.New("research: debug export is not configured")

package research

import "errors"

// ErrNotFound is a missing job or a job owned by someone else.
var ErrNotFound = errors.New("research: job not found")

// ErrPlanInvalid means the model did not produce a valid plan. The job stays in planning.
var ErrPlanInvalid = errors.New("research: plan invalid")

// ErrWrongShape means the report's sections do not follow the method the plan
// chose. The writer's one repair call did not fix it, so the draft is rejected.
var ErrWrongShape = errors.New("research: the report's sections do not follow the method")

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

// ErrStopUnsupported means the configured backend cannot return a job to review.
var ErrStopUnsupported = errors.New("research: this store cannot stop a job")

// ErrRelationsUnderived means the redraft of a changed plan's arrows failed, so the edit was
// refused. Saving the edit would keep arrows that describe the plan the reader has left
// behind; saving it with none would drop the argument.
var ErrRelationsUnderived = errors.New("research: the plan's connections could not be redrawn")

// The question scope shapes a create can be refused for.
var (
	ErrScopeEmptyKinds    = errors.New("research: question scope names no kinds to search")
	ErrScopeOtherKind     = errors.New("research: the other kind is never searched")
	ErrScopeUnknownKind   = errors.New("research: question scope names a kind this library does not hold")
	ErrScopeRepeatedKind  = errors.New("research: question scope names the same kind twice")
	ErrScopeInvertedRange = errors.New("research: the from date is after the to date")
	ErrScopeRangeSilent   = errors.New("research: a date bound was set without saying the range was chosen")

	ErrScopeUnknownNewsMode = errors.New("research: question scope names a news mode that is not all, only or exclude")
	ErrScopeNoJournalism    = errors.New("research: this library has no journalism documents, so news only cannot be searched")
	ErrScopeOnlyJournalism  = errors.New("research: the chosen kinds hold only journalism documents, so excluding news leaves nothing to search")
)

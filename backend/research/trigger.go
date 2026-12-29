package research

import "github.com/commoddity/tributary/backend/model"

// TriggerPinsJob reports whether a question the operator marked as likely to be
// refused should start on the refusal hop.
//
// A follow-up scans its own question and the question of the job it continues, so a
// pinned parent keeps its follow-up off the primary. Retrieved passages are never
// scanned.
func TriggerPinsJob(terms []string, parentQuestion, question string) bool {
	if len(terms) == 0 {
		return false
	}
	if model.TriggerHit(terms, question) {
		return true
	}
	return parentQuestion != "" && model.TriggerHit(terms, parentQuestion)
}

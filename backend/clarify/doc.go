// Package clarify answers a follow-up question from a finished report's evidence.
//
// It is the one answer path the product still offers beside a research job: one
// retrieval, one generation, then a code check that every citation points at text the
// server holds. A claim without a surviving citation is not printed as an answer.
//
// This package replaced backend/chat. What survived is the part that was a contract
// rather than an engine: passage assembly, quote verification, citation repair and the
// ungrounded-specifics check. What did not survive is the second, uncited answer route
// it served, the query-rewriting step and the answer-phase tool loop.
package clarify

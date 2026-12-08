// Package chat is DEPRECATED. Do not build anything on it, and do not measure it.
//
// Chat was a second, uncited way to answer a question. F07 removed it from the product: every
// typed question becomes a research job, because the product's value is an answer grounded in
// the corpus with a citation on every claim, and keeping a faster path with weaker guarantees
// invited the wrong one. The toggle is gone and `POST /v1/chat` has no UI caller.
//
// What remains here is the machinery F10's clarification reuses — one retrieval, one
// generation, verify-and-cite — reading from a finished report's own evidence rather than the
// whole corpus. It stays until that is built on the report path, at which point this package
// and `POST /v1/chat` should be deleted.
//
// # Why this comment is emphatic
//
// A whole feature's worth of evaluation was spent measuring this package. Its prompts were
// improved, its citation bugs fixed, its judged scores reported — and none of it reached the
// only path the product ships. Every one of those findings had to be re-derived against
// research mode afterwards. If you are about to improve something in here, check first whether
// `backend/research` has the same problem, because that is where readers actually are.
//
// Specifically, do not:
//
//   - treat a judged score measured through this package as a statement about the product;
//   - port a rule from `chat_answer.prompt` here instead of into `research_write.prompt`;
//   - add a question set with `mode: grounded`, which is scored on this package's rubric.
//
// `reading.NormalizeQuote` and `reading.QuoteAppears` used to live here. They were moved out
// because a research job and an evaluation need the same comparison and had each grown their
// own, disagreeing about punctuation.
package chat

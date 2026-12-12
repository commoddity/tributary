# Google Form fields for gathering questions

The web-form version of `question-intake.md`. Copy these into a new Google Form, and paste the
form's description from that file so the wording has one source.

Each entry below is one form item. The **title must be copied exactly**: the CSV importer
classifies columns by their titles, and a renamed one is silently ignored. `ParseFormsCSV` reads
them, and `forms_test.go` pins the titles it accepts.

Turn on **Settings → Responses → Collect email addresses**. The importer reads that column as the
author, which is how a set records whose questions it holds.

Then **Responses → Link to Sheets**, and export that sheet as CSV when answers arrive.

## Form settings

- **Title:** Questions for a research assistant
- **Description:** the "What this is" section of `question-intake.md`, then **The one rule**.
- **Collect email addresses:** ON
- **Limit to 1 response:** OFF, so one person can send a second batch later

## Form items

Repeat items 2 to 4 for each question, numbering the titles as `1`, `2`, `3`.

| # | Title | Type | Required | Help text |
| --- | --- | --- | --- | --- |
| 1 | `Email Address` | short answer, collected | yes | — |
| 2 | `Your question 1` | paragraph | yes | "The question you actually want answered. One sentence is fine." |
| 3 | `What a good answer 1 would have to contain` | paragraph | yes | "Two or three sentences. The standard, not the answer: what would make it right, and what would make it wrong?" |
| 4 | `Where you would look 1` | paragraph | no | "A guess, not a requirement. This is recorded as a guess and never treated as the answer's location." |
| 5 | `Anything else` | paragraph | no | "A question you held back, a term you were unsure about, a disagreement you suspect." |

A question returned without item 3 is reported by the importer rather than imported, because the
notes are what the judge scores against and a question scored against nothing passes by default.

## Importing

```bash
tributary-cli eval question-import \
  --csv  backend/evals/out/labelling/form-responses.csv \
  --out  backend/evals/out/reader-questions.yaml
tributary-cli eval run --set backend/evals/out/reader-questions.yaml --max-cost 2.00
```

Both output paths are under `backend/evals/out/` because a set outside `backend/evals/sample/` is
private, and the runner refuses any other output directory for one.

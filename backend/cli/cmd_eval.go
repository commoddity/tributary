package cli

import (
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/spf13/cobra"
)

func (r *runtime) cmdEval() *cobra.Command {
	root := &cobra.Command{
		Use:   "eval",
		Short: "Run evaluation workflows",
		Long:  "Score question sets, judge answers, build controls, and compare against evaluation floors.",
	}
	root.AddCommand(
		r.legacyCmd("run", "Score a question set", evalRun, func(c *cobra.Command) {
			c.Flags().String("config", "", "config file")
			c.Flags().String("set", "", "question set YAML")
			c.Flags().String("out", "", "output directory")
			c.Flags().Float64("max-cost", 2.00, "maximum spend in USD")
			c.Flags().String("judge-role", string(model.RoleJudge), "model role used for judging")
			c.Flags().Int("judge-votes", 3, "reading-dimension judge votes (majority wins)")
			c.Flags().String("only", "", "run only the question with this id")
			c.Flags().Bool("dry-run", false, "print the plan and estimated cost, then exit")
			c.Flags().Bool("retrieval-only", false, "score retrieval only")
			c.Flags().Bool("no-pricing", false, "do not price calls from the rate table")
			c.Flags().String("baselines", "", "baselines to compare against")
			c.Flags().String("models", "", "chat models to sweep")
			c.Flags().String("rerankers", "", "rerankers to sweep")
			c.Flags().String("api-url", "", "live API base URL for API-mode eval (profiling)")
			c.Flags().String("api-client-id", "", "client id for API-mode eval")
			c.Flags().String("api-client-secret", "", "client secret for API-mode eval")
		}),
		r.legacyCmd("labels", "Write a calibration skeleton for a set", evalLabels, func(c *cobra.Command) {
			c.Flags().String("set", "", "question set YAML")
			c.Flags().String("out", "", "labels file to write")
		}),
		r.legacyCmd("publish-check", "Check whether a report is publishable", evalPublishCheck, func(c *cobra.Command) {
			c.Flags().String("report", "", "report.json to check")
			c.Flags().String("set", "", "the question set the run used")
		}),
		r.legacyCmd("label-sheet", "Write a human labelling sheet from a report", evalLabelSheet, func(c *cobra.Command) {
			c.Flags().String("report", "", "report.json from a judged run")
			c.Flags().String("out", "", "directory to write the sheet into")
			c.Flags().Int("limit", 30, "how many answers to include (0 for all)")
			c.Flags().String("set", "", "question set for standards when the report omits them")
			c.Flags().String("dimensions", "", "rubric dimensions to ask about")
		}),
		r.legacyCmd("reader-review", "Compare human labels to a judged report", evalReaderReview, func(c *cobra.Command) {
			c.Flags().String("report", "", "report.json from a judged run")
			c.Flags().String("out", "", "review markdown file to write")
			c.Flags().Int("limit", 0, "how many answers to include (0 for all)")
		}),
		r.legacyCmd("reports", "Summarise one or more stored reports", evalReports, func(c *cobra.Command) {
			c.Flags().String("report", "", "report.json to read (repeatable)")
			c.Flags().String("out", "", "summary file to write")
			c.Flags().Int("limit", 0, "how many answers to include (0 for all)")
		}),
		r.legacyCmd("question-import", "Turn a question intake into a runnable set", evalQuestionImport, func(c *cobra.Command) {
			c.Flags().String("sheet", "", "filled-in question-intake.md")
			c.Flags().String("csv", "", "form CSV export")
			c.Flags().String("out", "", "question set YAML to write")
			c.Flags().String("name", "reader-questions", "name for the set")
		}),
		r.legacyCmd("label-import", "Import human labels from a sheet", evalLabelImport, func(c *cobra.Command) {
			c.Flags().String("sheet", "", "filled label sheet")
			c.Flags().String("out", "", "labels YAML to write")
		}),
		r.legacyCmd("replay", "Re-write a finished research report from its evidence", evalReplay, func(c *cobra.Command) {
			c.Flags().String("config", "", "config file")
			c.Flags().String("job", "", "research job id to replay")
			c.Flags().Int("reps", 3, "how many times to re-write the report")
			c.Flags().String("out", "", "file to write the comparison to")
			c.Flags().Float64("temperature", -1, "sampling temperature for the replays")
		}),
		r.legacyCmd("judge-agreement", "Measure judge stability on the same answers", evalJudgeAgreement, func(c *cobra.Command) {
			c.Flags().String("config", "", "config file")
			c.Flags().String("report", "", "report.json from a judged run")
			c.Flags().String("out", "", "file to write the comparison to")
			c.Flags().Int("runs", 3, "how many times to re-score each answer")
			c.Flags().Int("limit", 3, "how many answers to re-score")
		}),
		r.legacyCmd("compare", "Compare metric ranges across labeled run groups", evalCompareRuns, func(c *cobra.Command) {
			c.Flags().StringArray("group", nil, "LABEL=DIR (repeatable)")
			c.Flags().String("metric", "recall@5", "metric to compare")
		}),
		r.legacyCmd("regression", "Run a cap-bounded regression pass", evalRegression, func(c *cobra.Command) {
			c.Flags().String("config", "", "config file")
			c.Flags().String("clarify-unit", "chunk", "clarification unit: chunk or section")
			c.Flags().Int("clarify-budget-tokens", 0, "clarification budget tokens; 0 uses the config")
			c.Flags().String("set", "", "question set YAML")
			c.Flags().String("out", "", "output directory")
			c.Flags().Float64("max-cost", 0, "maximum spend in USD")
			c.Flags().String("baselines", string(evals.BaselineResearch), "baselines to run")
			c.Flags().String("judge-role", string(model.RoleJudge), "model role used for judging")
			c.Flags().Int("judge-votes", 3, "reading-dimension judge votes (majority wins)")
			c.Flags().Bool("dry-run", false, "print the plan and exit without calling a model")
			c.Flags().Bool("rejudge", false, "re-judge the latest stored report for each question with the current passage resolution instead of running research")
			c.Flags().String("api-url", "", "live API base URL for API-mode eval (profiling)")
			c.Flags().String("api-client-id", "", "client id for API-mode eval")
			c.Flags().String("api-client-secret", "", "client secret for API-mode eval")
		}),
		r.legacyCmd("ingest", "Score EPUB extraction shapes before an import", evalIngest, func(c *cobra.Command) {
			c.Flags().String("manifest", "", "JSONL manifest of local file items")
			c.Flags().String("out", "backend/evals/out/ingest", "directory for scorecard.json")
			c.Flags().Bool("json", false, "print the scorecard as JSON")
		}),
		r.cmdEvalControls(),
		r.cmdEvalFloor(),
		r.legacyCmd("benefit", "Write the post-harvest checkpoint benefit sheet from a run's captured coverage", evalBenefit, func(c *cobra.Command) {
			c.Flags().String("dir", "", "the eval output directory holding coverage/")
			c.Flags().String("out", "", "where to write the sheet (default: <dir>/benefit.json)")
			c.Flags().Bool("summary", false, "print the measured result instead of rewriting the sheet")
		}),
	)
	return root
}

func (r *runtime) cmdEvalControls() *cobra.Command {
	root := &cobra.Command{
		Use:   "controls",
		Short: "Build and judge evaluation controls",
		Long:  "Build known-bad copies of stored reports, judge them, and decide whether each dimension can fail.",
	}
	root.AddCommand(
		r.legacyCmd("make", "Build controls from judged reports", evalControlsMake, func(c *cobra.Command) {
			c.Flags().String("config", "", "config file")
			c.Flags().String("out", "", "controls directory")
			c.Flags().Bool("generate", false, "add model-written controls")
			c.Flags().Float64("max-cost", 0, "maximum spend in USD")
			c.Flags().Int("concurrency", 4, "how many rewrites to run at once")
			c.Flags().StringArray("transform", nil, "only regenerate this transform (repeatable)")
			c.Flags().Bool("dry-run", false, "print the plan and estimate, then exit")
			c.Flags().StringArray("report", nil, "report.json of a judged run (repeatable)")
			c.Flags().StringArray("set", nil, "question set for targets and notes (repeatable)")
		}),
		r.legacyCmd("judge", "Judge controls for a measurement label", evalControlsJudge, func(c *cobra.Command) {
			c.Flags().String("config", "", "config file")
			c.Flags().String("controls", "", "controls directory from make")
			c.Flags().String("label", "", "step name for this measurement")
			c.Flags().Int("reps", 3, "how many times to judge each item")
			c.Flags().Int("concurrency", 4, "how many items to judge at once")
			c.Flags().StringArray("dimension", nil, "only judge this dimension (repeatable)")
			c.Flags().Int("sample-per-dimension", 0, "judge at most this many controls per dimension")
			c.Flags().Bool("allow-untargeted", false, "measure a dimension with no targeted question")
			c.Flags().String("judge-role", string(model.RoleJudge), "model role used for judging")
			c.Flags().Int("judge-votes", 3, "reading-dimension judge votes (majority wins)")
			c.Flags().Float64("max-cost", 0, "maximum spend in USD")
			c.Flags().Bool("dry-run", false, "print the plan and estimate, then exit")
			c.Flags().Bool("replace", false, "overwrite an existing label")
			c.Flags().StringArray("set", nil, "question set to override targets (repeatable)")
		}),
		r.legacyCmd("summarise", "Recompute validation from stored results", evalControlsSummarise, func(c *cobra.Command) {
			c.Flags().String("controls", "", "controls directory")
			c.Flags().String("label", "", "label to summarise")
			c.Flags().String("confirmations", "", "confirmations file")
		}),
		r.legacyCmd("compare", "Print two control labels side by side", evalControlsCompare, func(c *cobra.Command) {
			c.Flags().String("controls", "", "controls directory")
			c.Flags().String("a", "", "first label")
			c.Flags().String("b", "", "second label")
		}),
		r.legacyCmd("sheet", "Re-render spot-check and confirmations", evalControlsSheet, func(c *cobra.Command) {
			c.Flags().String("controls", "", "controls directory")
		}),
		r.legacyCmd("score", "Score a label from control text alone", evalControlsScore, func(c *cobra.Command) {
			c.Flags().String("controls", "", "controls directory")
			c.Flags().String("label", "", "label name")
		}),
	)
	return root
}

func (r *runtime) cmdEvalFloor() *cobra.Command {
	root := &cobra.Command{
		Use:   "floor",
		Short: "Record and check evaluation floors",
		Long:  "Record what the key dimensions measured, and compare a fresh label against it.",
	}
	root.AddCommand(
		r.legacyCmd("show", "Print the tracked floor record", evalFloorShow, func(c *cobra.Command) {
			c.Flags().String("floor", "", "floor file")
		}),
		r.legacyCmd("check", "Compare a label against the floor", evalFloorCheck, func(c *cobra.Command) {
			c.Flags().String("floor", "", "floor file")
			c.Flags().String("controls", "", "controls directory")
			c.Flags().String("label", "", "label to check")
			c.Flags().String("report", "", "stored run for product pass rate")
			c.Flags().StringArray("set", nil, "question set for confirmations (repeatable)")
		}),
		r.legacyCmd("gap", "Name controls a dimension passed but should have failed", evalFloorGap, func(c *cobra.Command) {
			c.Flags().String("floor", "", "floor file")
			c.Flags().String("controls", "", "controls directory")
			c.Flags().String("label", "", "label to explain")
			c.Flags().String("dimension", "", "dimension to explain")
		}),
		r.legacyCmd("set", "Record a label as the new floor", evalFloorSet, func(c *cobra.Command) {
			c.Flags().String("floor", "", "floor file")
			c.Flags().String("controls", "", "controls directory")
			c.Flags().String("label", "", "label to record")
			c.Flags().Bool("yes", false, "confirm the record changes")
			c.Flags().Bool("allow-lower", false, "permit lowering a floor")
			c.Flags().StringArray("target", nil, "set a target as DIMENSION=0.95 (repeatable)")
		}),
	)
	_ = evals.FloorFile
	return root
}

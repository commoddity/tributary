package evals

import "testing"

func TestSkeletonCoverageIsAReportLevelDimension(t *testing.T) {
	inResearch := false
	for _, dimension := range researchDimensions {
		if dimension == DimSkeletonCoverage {
			inResearch = true
		}
	}
	if !inResearch {
		t.Fatal("skeleton_coverage is not among the research dimensions")
	}
	if ApplicableDimensions(Question{Mode: ModeResearch})[0] == DimSkeletonCoverage {
		t.Fatal("skeleton_coverage was placed first; the dimensions keep their declared order")
	}
}

func TestSkeletonCoverageHasAQuestionForAPersonToJudge(t *testing.T) {
	if dimensionQuestion(DimSkeletonCoverage) == "" {
		t.Fatal("skeleton_coverage has no question, so a person cannot judge it")
	}
}

package exposure

import "testing"

func TestSummarize(t *testing.T) {
	sum := Summarize([]Estimate{
		{StructureID: 1, Method: MethodManualCount, DailyImpressions: 1000, ConfidenceScore: 0.9},
		{StructureID: 2, Method: MethodOSMFallback, DailyImpressions: 500, ConfidenceScore: 0.5},
	})
	if sum.TotalStructures != 2 || sum.CalibratedStructures != 1 || sum.TotalDailyImpressions != 1500 {
		t.Fatalf("unexpected summary: %+v", sum)
	}
}

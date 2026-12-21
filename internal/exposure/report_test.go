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

func TestEffectiveCPM(t *testing.T) {
	cpm := EffectiveCPM(70000, 100000, 7)
	if cpm != 700 {
		t.Fatalf("expected 700 CPM, got %v", cpm)
	}
}

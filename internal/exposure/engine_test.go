package exposure

import "testing"

func TestCompute(t *testing.T) {
	est, err := Compute(Input{
		StructureID:     42,
		DailyVolume:     10000,
		VisibilityRatio: 0.5,
		FacingFactor:    1.0,
		Method:          MethodManualCount,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if est.DailyImpressions != 5000 {
		t.Fatalf("expected 5000 daily impressions, got %d", est.DailyImpressions)
	}
	if est.WeeklyImpressions != 35000 {
		t.Fatalf("expected 35000 weekly impressions, got %d", est.WeeklyImpressions)
	}
	if est.ConfidenceScore != 0.9 {
		t.Fatalf("expected 0.9 confidence, got %v", est.ConfidenceScore)
	}
}

func TestComputeNegativeVolume(t *testing.T) {
	if _, err := Compute(Input{DailyVolume: -1}); err == nil {
		t.Fatal("expected error for negative volume")
	}
}

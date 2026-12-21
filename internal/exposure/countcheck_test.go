package exposure

import (
	"testing"
	"time"
)

func TestCheckCount(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	res := CheckCount(CountRecord{
		StructureID: 1,
		DailyVolume: 25000,
		ObservedAt:  now.Add(-2 * time.Hour),
		Verified:    true,
	}, now)
	if !res.Accepted {
		t.Fatalf("expected accepted count, got %s", res.Reason)
	}
}

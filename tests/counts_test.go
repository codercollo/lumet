package tests

import (
	"testing"

	"github.com/codercollo/lumet/internal/exposure"
)

func TestCountsIntegrationBaseline(t *testing.T) {
	est, err := exposure.Compute(exposure.Input{
		StructureID: 10,
		DailyVolume: 8000,
		Method:      exposure.MethodTrafficSensor,
	})
	if err != nil || est.DailyImpressions <= 0 {
		t.Fatalf("unexpected estimate: %+v, err=%v", est, err)
	}
}

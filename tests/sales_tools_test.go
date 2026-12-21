package tests

import (
	"testing"

	"github.com/codercollo/lumet/internal/exposure"
)

func TestEffectiveCPMFormula(t *testing.T) {
	low := exposure.EffectiveCPM(140000, 200000, 14)
	high := exposure.EffectiveCPM(140000, 100000, 14)
	if !(low < high) {
		t.Fatalf("expected low CPM (%v) < high CPM (%v)", low, high)
	}
}

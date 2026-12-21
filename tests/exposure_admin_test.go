package tests

import (
	"testing"

	"github.com/codercollo/lumet/internal/exposure"
)

func TestExposureAdminReportEmpty(t *testing.T) {
	sum := exposure.Summarize(nil)
	if sum.TotalStructures != 0 {
		t.Fatalf("expected 0 structures, got %d", sum.TotalStructures)
	}
}

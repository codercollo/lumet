package tests

import (
	"testing"

	"github.com/codercollo/lumet/internal/billing"
)

func TestPlanPricingAndMasking(t *testing.T) {
	price, limit, err := billing.PlanPriceKES("growth")
	if err != nil || price != 7500 || limit != 100 {
		t.Fatalf("unexpected plan: price=%d limit=%d err=%v", price, limit, err)
	}
	if billing.MaskPhone("254712345678") != "***5678" {
		t.Fatal("unexpected phone mask")
	}
}

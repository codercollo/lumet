package billing

import (
	"context"
	"errors"
	"time"
)

var (
	ErrPaymentPending = errors.New("operator already has a pending payment")
	ErrInvalidPlan    = errors.New("unknown subscription plan")
)

type ChargeRequest struct {
	AmountKES         int
	Phone             string
	ExternalReference string
	CallbackURL       string
}

type ChargeResponse struct {
	ProviderReference string
	CheckoutRequestID string
	Status            string
}

type StatusResponse struct {
	Status        string
	MPesaReceipt  string
	FailureReason string
	Raw           map[string]any
}

type Provider interface {
	Charge(ctx context.Context, req ChargeRequest) (ChargeResponse, error)
	Status(ctx context.Context, reference string) (StatusResponse, error)
}

func PlanPriceKES(plan string) (int, int, error) {
	switch plan {
	case "starter":
		return 3500, 25, nil
	case "growth":
		return 7500, 100, nil
	case "network":
		return 15000, 300, nil
	default:
		return 0, 0, ErrInvalidPlan
	}
}

func NextPeriodEnd(start time.Time) time.Time {
	return start.AddDate(0, 1, 0)
}

func MaskPhone(phone string) string {
	if len(phone) <= 4 {
		return "****"
	}
	return "***" + phone[len(phone)-4:]
}

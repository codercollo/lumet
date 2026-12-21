package billing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPayHeroChargeAndStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Basic test-token" {
			t.Fatalf("unexpected auth header: %s", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/api/v2/payments":
			w.WriteHeader(http.StatusAccepted)
			_ = json.NewEncoder(w).Encode(map[string]any{"reference": "ph_1", "status": "QUEUED"})
		case "/api/v2/transaction-status":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "SUCCESS", "mpesa_receipt_number": "QAB123XYZ"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewPayHeroClient(srv.URL, "test-token", 7)
	ch, err := client.Charge(context.Background(), ChargeRequest{
		AmountKES:         3500,
		Phone:             "254700000000",
		ExternalReference: "ref-1",
		CallbackURL:       "https://example.test/webhook",
	})
	if err != nil || ch.Status != "QUEUED" {
		t.Fatalf("unexpected charge result: %+v, err=%v", ch, err)
	}
	st, err := client.Status(context.Background(), "ref-1")
	if err != nil || st.Status != "SUCCESS" || st.MPesaReceipt != "QAB123XYZ" {
		t.Fatalf("unexpected status result: %+v, err=%v", st, err)
	}
}

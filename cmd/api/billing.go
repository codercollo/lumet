package main

import (
	"crypto/subtle"
	"net/http"
	"os"
)

func (app *application) handleBillingStatus(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{
		"billing": map[string]any{
			"plan":            "starter",
			"status":          "trialing",
			"price_kes":       3500,
			"structure_limit": 25,
		},
	}, nil)
}

func (app *application) handleBillingCheckout(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Plan  string `json:"plan"`
		Phone string `json:"phone"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusAccepted, envelope{"status": "pending", "plan": input.Plan}, nil)
}

func (app *application) handleListPayments(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"payments": []any{}}, nil)
}

func (app *application) handleGetPayment(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"status": "pending"}, nil)
}

func (app *application) handlePayHeroWebhook(w http.ResponseWriter, r *http.Request) {
	secret := r.PathValue("secret")
	expected := os.Getenv("PAYHERO_WEBHOOK_SECRET")
	if expected == "" || subtle.ConstantTimeCompare([]byte(secret), []byte(expected)) != 1 {
		app.notFoundResponse(w, r)
		return
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"acknowledged": true}, nil)
}

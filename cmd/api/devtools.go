package main

import "net/http"

func (app *application) handleDevListPayments(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"payments": []any{}}, nil)
}

func (app *application) handleDevSimulatePayment(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Outcome string `json:"outcome"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"simulated": input.Outcome}, nil)
}

func (app *application) handleDevAdvanceSubscription(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Days int `json:"days"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"advanced_days": input.Days}, nil)
}

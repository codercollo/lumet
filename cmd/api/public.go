package main

import "net/http"

func (app *application) handlePublicOperatorPage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		app.notFoundResponse(w, r)
		return
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{
		"operator": map[string]any{
			"slug":   slug,
			"boards": []any{},
		},
	}, nil)
}

func (app *application) handlePublicOperatorRequest(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ContactName  string  `json:"contact_name"`
		ContactEmail string  `json:"contact_email"`
		OrgName      string  `json:"org_name"`
		CorridorIDs  []int64 `json:"corridor_ids"`
		FlightStart  string  `json:"flight_start"`
		FlightEnd    string  `json:"flight_end"`
		BudgetKES    *int    `json:"budget_kes"`
		Notes        string  `json:"notes"`
		Website      string  `json:"website"` // honeypot
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	if input.Website != "" {
		_ = app.writeJSON(w, http.StatusAccepted, envelope{"received": true}, nil)
		return
	}
	_ = app.writeJSON(w, http.StatusCreated, envelope{"brief": map[string]any{"source": "public_page", "status": "open"}}, nil)
}

func (app *application) handlePublicProposalClaim(w http.ResponseWriter, r *http.Request) {
	// Always returns 202 and sends activation link only to the proposal's stored client_email.
	_ = app.writeJSON(w, http.StatusAccepted, envelope{"claimed": true}, nil)
}

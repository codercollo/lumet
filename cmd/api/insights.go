package main

import "net/http"

func (app *application) handleDashboard(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{
		"dashboard": map[string]any{
			"expiring_holds_24h":     []any{},
			"accepted_not_won":       []any{},
			"renewals_due_60d":       []any{},
			"vacancies_30d":          []any{},
			"occupancy_30d_pct":      0.0,
			"stale_listings":         []any{},
		},
	}, nil)
}

func (app *application) handleVacancies(w http.ResponseWriter, r *http.Request) {
	win := r.URL.Query().Get("window")
	if win == "" {
		win = "30"
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"window": win, "vacancies": []any{}}, nil)
}

func (app *application) handleRenewals(w http.ResponseWriter, r *http.Request) {
	win := r.URL.Query().Get("window")
	if win == "" {
		win = "60"
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"window": win, "renewals": []any{}}, nil)
}

func (app *application) handleRenewReservation(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusCreated, envelope{"draft_created": true}, nil)
}

func (app *application) handleSalesHistory(w http.ResponseWriter, r *http.Request) {
	group := r.URL.Query().Get("group")
	if group == "" {
		group = "board"
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"group": group, "items": []any{}}, nil)
}

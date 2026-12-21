package main

import "net/http"

func (app *application) handleBuyerAvailability(w http.ResponseWriter, r *http.Request) {
	// Returns anonymous counts only (no operator names, rates, or notes).
	_ = app.writeJSON(w, http.StatusOK, envelope{
		"availability": map[string]any{
			"boards_count":    0,
			"operators_count": 0,
		},
	}, nil)
}

func (app *application) handleBuyerListBriefs(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"briefs": []any{}}, nil)
}

func (app *application) handleBuyerCreateBrief(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       string  `json:"title"`
		CorridorIDs []int64 `json:"corridor_ids"`
		FlightStart string  `json:"flight_start"`
		FlightEnd   string  `json:"flight_end"`
		BudgetKES   *int    `json:"budget_kes"`
		Notes       string  `json:"notes"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusCreated, envelope{
		"brief": map[string]any{
			"title":   input.Title,
			"source":  "network",
			"status":  "open",
			"targets": 0,
		},
	}, nil)
}

func (app *application) handleBuyerCloseBrief(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"status": "closed"}, nil)
}

func (app *application) handleBuyerListCampaigns(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"campaigns": []any{}}, nil)
}

func (app *application) handleBuyerCreateCampaign(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string  `json:"name"`
		QuoteIDs []int64 `json:"quote_ids"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusCreated, envelope{"campaign": input}, nil)
}

func (app *application) handleBuyerGetCampaign(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = app.writeJSON(w, http.StatusOK, envelope{
		"campaign": map[string]any{
			"id":     id,
			"quotes": []any{},
			"report": map[string]any{"weekly_p10": 0, "weekly_p50": 0, "weekly_p90": 0},
		},
	}, nil)
}

func (app *application) handleBuyerUpdateCampaign(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"updated": true}, nil)
}

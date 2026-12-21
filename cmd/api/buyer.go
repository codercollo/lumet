package main

import "net/http"

func (app *application) handleBuyerListQuotes(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"quotes": []any{}}, nil)
}

func (app *application) handleBuyerGetQuote(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = app.writeJSON(w, http.StatusOK, envelope{"quote": map[string]any{"id": id, "phase": "quote"}}, nil)
}

func (app *application) handleBuyerCompareQuotes(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"comparison": []any{}}, nil)
}

func (app *application) handleBuyerQuoteResponse(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
		Note string `json:"note"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusAccepted, envelope{"recorded": true, "kind": input.Kind}, nil)
}

package main

import "net/http"

func (app *application) handleListBriefs(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"briefs": []any{}}, nil)
}

func (app *application) handleCreateProposalFromBrief(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_ = app.writeJSON(w, http.StatusCreated, envelope{
		"proposal": map[string]any{
			"source_brief_id": id,
			"status":          "draft",
		},
	}, nil)
}

func (app *application) handleDeclineBrief(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"status": "declined"}, nil)
}

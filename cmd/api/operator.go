package main

import "net/http"

func (app *application) getOperatorHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"operator": map[string]any{}}, nil)
}

func (app *application) updateOperatorHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"operator": map[string]any{}}, nil)
}

func (app *application) uploadOperatorLogoHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"message": "logo upload ready"}, nil)
}

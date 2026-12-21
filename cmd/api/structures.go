package main

import "net/http"

func (app *application) listCorridorsHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"corridors": []any{}}, nil)
}

func (app *application) listStructuresHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"structures": []any{}, "metadata": map[string]any{}}, nil)
}

func (app *application) mapStructuresHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"pins": []any{}}, nil)
}

func (app *application) showStructureHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"structure": map[string]any{}}, nil)
}

func (app *application) createStructureHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusCreated, envelope{"structure": map[string]any{}}, nil)
}

func (app *application) updateStructureHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"structure": map[string]any{}}, nil)
}

func (app *application) deleteStructureHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"message": "structure deleted"}, nil)
}

func (app *application) importStructuresHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusCreated, envelope{"imported": 0}, nil)
}

func (app *application) uploadStructurePhotoHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusCreated, envelope{"photo": map[string]any{}}, nil)
}

func (app *application) deleteStructurePhotoHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"message": "photo deleted"}, nil)
}

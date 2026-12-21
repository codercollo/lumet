package main

import "net/http"

func (app *application) handleListPackages(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"packages": []any{}}, nil)
}

func (app *application) handleCreatePackage(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name         string  `json:"name"`
		StructureIDs []int64 `json:"structure_ids"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusCreated, envelope{"package": input}, nil)
}

func (app *application) handleUpdatePackage(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"updated": true}, nil)
}

func (app *application) handleDeletePackage(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

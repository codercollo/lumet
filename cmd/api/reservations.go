package main

import "net/http"

func (app *application) handleListReservations(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"reservations": []any{}}, nil)
}

func (app *application) handleCreateReservation(w http.ResponseWriter, r *http.Request) {
	var input struct {
		StructureID int64  `json:"structure_id"`
		StartsOn    string `json:"starts_on"`
		EndsOn      string `json:"ends_on"`
		ClientName  string `json:"client_name"`
		PriceKES    *int   `json:"price_kes"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusCreated, envelope{"reservation": input}, nil)
}

func (app *application) handleReleaseReservation(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"status": "released"}, nil)
}

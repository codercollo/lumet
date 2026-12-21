package main

import (
	"net/http"

	"github.com/codercollo/lumet/internal/exposure"
)

func (app *application) handleAdminExposureSummary(w http.ResponseWriter, r *http.Request) {
	summary := exposure.Summarize(nil)
	_ = app.writeJSON(w, http.StatusOK, envelope{"summary": summary}, nil)
}

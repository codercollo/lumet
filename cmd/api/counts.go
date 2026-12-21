package main

import (
	"net/http"

	"github.com/codercollo/lumet/internal/exposure"
)

func (app *application) handleCreateCount(w http.ResponseWriter, r *http.Request) {
	var input struct {
		StructureID     int64   `json:"structure_id"`
		DailyVolume     int     `json:"daily_volume"`
		VisibilityRatio float64 `json:"visibility_ratio"`
		FacingFactor    float64 `json:"facing_factor"`
		Method          string  `json:"method"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	method := exposure.Method(input.Method)
	if method == "" {
		method = exposure.MethodManualCount
	}
	est, err := exposure.Compute(exposure.Input{
		StructureID:     input.StructureID,
		DailyVolume:     input.DailyVolume,
		VisibilityRatio: input.VisibilityRatio,
		FacingFactor:    input.FacingFactor,
		Method:          method,
	})
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusCreated, envelope{"estimate": est}, nil)
}

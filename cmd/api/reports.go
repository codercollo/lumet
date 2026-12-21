package main

import (
	"fmt"
	"net/http"
)

func (app *application) handleReports(w http.ResponseWriter, r *http.Request) {
	group := r.URL.Query().Get("group")
	if group == "" {
		group = "board"
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{
		"group":   group,
		"rows":    []any{},
		"summary": map[string]any{"revenue_kes": 0, "booked_days": 0, "occupancy_pct": 0.0},
	}, nil)
}

func (app *application) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", kind+".csv"))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("id,kind\n"))
}

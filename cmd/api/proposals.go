package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"time"
)

var (
	ErrProposalConflict = errors.New("proposal state or reservation conflict")
	ErrLinkExpired      = errors.New("proposal link expired or closed")
)

func generateSlug() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func proposalPhase(flightEnd time.Time, status string, now time.Time) (string, bool) {
	switch status {
	case "lost", "cancelled":
		return "", false
	case "won":
		if now.After(flightEnd.AddDate(0, 0, 90)) {
			return "report", false
		}
		if now.After(flightEnd) {
			return "report", true
		}
		return "quote", true
	default:
		if now.After(flightEnd) {
			return "", false
		}
		return "quote", true
	}
}

func (app *application) handleListProposals(w http.ResponseWriter, r *http.Request) {
	_ = app.writeJSON(w, http.StatusOK, envelope{"proposals": []any{}}, nil)
}

func (app *application) handleCreateProposal(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ClientName  string `json:"client_name"`
		ClientEmail string `json:"client_email"`
		Title       string `json:"title"`
		FlightStart string `json:"flight_start"`
		FlightEnd   string `json:"flight_end"`
		HoldHours   int16  `json:"hold_hours"`
	}
	if err := app.readJSON(w, r, &input); err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	if input.HoldHours == 0 {
		input.HoldHours = 48
	}
	_ = app.writeJSON(w, http.StatusCreated, envelope{"proposal": input}, nil)
}

func (app *application) handleSendProposal(w http.ResponseWriter, r *http.Request) {
	slug, err := generateSlug()
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"status": "sent", "slug": slug}, nil)
}

func (app *application) handlePublicProposalView(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		app.notFoundResponse(w, r)
		return
	}
	_ = app.writeJSON(w, http.StatusOK, envelope{"slug": slug, "phase": "quote"}, nil)
}

func (app *application) handlePublicProposalResponse(w http.ResponseWriter, r *http.Request) {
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

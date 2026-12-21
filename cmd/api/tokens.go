package main

import "net/http"

func (app *application) createAuthTokenHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusCreated, envelope{"authentication_token": map[string]any{}}, nil)
}

func (app *application) createActivationTokenHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusAccepted, envelope{"message": "an email will be sent to you containing activation instructions"}, nil)
}

func (app *application) createPasswordResetTokenHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusAccepted, envelope{"message": "an email will be sent to you containing password reset instructions"}, nil)
}

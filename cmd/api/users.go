package main

import "net/http"

func (app *application) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusAccepted, envelope{"message": "signup endpoint ready"}, nil)
}

func (app *application) activateUserHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"message": "activation endpoint ready"}, nil)
}

func (app *application) updateUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"message": "password reset endpoint ready"}, nil)
}

func (app *application) meHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"user": app.contextGetUser(r)}, nil)
}

func (app *application) listOperatorUsersHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusOK, envelope{"users": []any{}}, nil)
}

func (app *application) inviteOperatorUserHandler(w http.ResponseWriter, r *http.Request) {
	app.writeJSON(w, http.StatusCreated, envelope{"message": "invite endpoint ready"}, nil)
}

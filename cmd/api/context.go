package main

import (
	"context"
	"net/http"
)

type contextKey string

const userContextKey = contextKey("user")

type ContextUser struct {
	ID          int64
	OperatorID  *int64
	BuyerID     *int64
	Email       string
	Name        string
	Permissions []string
}

func (app *application) contextSetUser(r *http.Request, u *ContextUser) *http.Request {
	ctx := context.WithValue(r.Context(), userContextKey, u)
	return r.WithContext(ctx)
}

func (app *application) contextGetUser(r *http.Request) *ContextUser {
	u, ok := r.Context().Value(userContextKey).(*ContextUser)
	if !ok {
		return nil
	}
	return u
}

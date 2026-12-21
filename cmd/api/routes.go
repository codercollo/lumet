package main

import (
	"expvar"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

func (app *application) routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))
	r.Use(httprate.LimitByIP(120, time.Minute))

	r.Get("/debug/vars", expvar.Handler().ServeHTTP)
	r.Handle("/files/*", http.StripPrefix("/files/", http.FileServer(http.Dir(app.config.uploadsDir))))

	r.Route("/v1", func(r chi.Router) {
		r.Get("/healthcheck", app.healthcheckHandler)
		r.Post("/users", app.registerUserHandler)
		r.Put("/users/activated", app.activateUserHandler)
		r.Put("/users/password", app.updateUserPasswordHandler)
		r.Post("/tokens/authentication", app.createAuthTokenHandler)
		r.Post("/tokens/activation", app.createActivationTokenHandler)
		r.Post("/tokens/password-reset", app.createPasswordResetTokenHandler)

		r.Group(func(r chi.Router) {
			r.Use(app.requireAuthenticatedUser)
			r.Get("/me", app.meHandler)
			r.Get("/operator", app.getOperatorHandler)
			r.Get("/corridors", app.listCorridorsHandler)

			r.With(app.requirePermission("operator:write")).Patch("/operator", app.updateOperatorHandler)
			r.With(app.requirePermission("operator:write")).Post("/operator/logo", app.uploadOperatorLogoHandler)
			r.With(app.requirePermission("users:write")).Get("/operator/users", app.listOperatorUsersHandler)
			r.With(app.requirePermission("users:write")).Post("/operator/users", app.inviteOperatorUserHandler)

			r.With(app.requirePermission("structures:read")).Get("/structures", app.listStructuresHandler)
			r.With(app.requirePermission("structures:read")).Get("/structures/map", app.mapStructuresHandler)
			r.With(app.requirePermission("structures:read")).Get("/structures/{id}", app.showStructureHandler)
			r.With(app.requirePermission("structures:write")).Post("/structures", app.createStructureHandler)
			r.With(app.requirePermission("structures:write")).Patch("/structures/{id}", app.updateStructureHandler)
			r.With(app.requirePermission("structures:write")).Delete("/structures/{id}", app.deleteStructureHandler)
			r.With(app.requirePermission("structures:write")).Post("/structures/import", app.importStructuresHandler)
			r.With(app.requirePermission("structures:write")).Post("/structures/{id}/photos", app.uploadStructurePhotoHandler)
			r.With(app.requirePermission("structures:write")).Delete("/structures/{id}/photos/{photoId}", app.deleteStructurePhotoHandler)
		})
	})

	return r
}

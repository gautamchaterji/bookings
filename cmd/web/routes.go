package main

import (
	"net/http"

	"github.com/gautamchaterji/bookings/pkg/handlers"

	"github.com/go-chi/chi/v5"
)

func routes() http.Handler {

	mux := chi.NewRouter()

	//Defining middleware
	mux.Use(NoSurf)
	mux.Use(SessionLoad)
	//Defining the routes
	mux.Get("/", handlers.Repo.Home)
	mux.Get("/about", handlers.Repo.About)
	return mux
}

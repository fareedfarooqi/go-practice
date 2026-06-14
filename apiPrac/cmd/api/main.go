package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi"
	"goapi/internal/handlers"
	log "github.com/sirupsen/logrus"
)

// Chi package is a flexible and easy to use package
// for web development.

// To install packages we write 'go mod tidy'

func main() {
	// Setting up logger so that when we print something
	// out we get the file and the line number.
	log.SetReportCaller(true)
	var r *chi.Mux = chi.NewRouter() // Pointer to Mux type which is just a struct to set up our api
	handlers.Handler(r) // This will setup or router i.e., endpoint definitions we want
	
	fmt.Println("Starting GO API Service...")

	// Start server with our HTTP package. This takes base location of our server
	// which in our case is localhost:8000 as well as our handler which our Mux
	// type satisfies.
	err := http.ListenAndServe("localhost:8000", r)
	if err != nil {
		log.Error(err)
	}
}
package handlers

import (
	"github.com/go-chi/chi"
	chimiddle "github.com/go-chi/chi/middleware"
	"goapi/internal/middleware"
)

// Middleware is essentially a function that gets called
// before the primary function which handles the endpoint.

// Capital 'H' is public function now accessible to all.
func Handler(r *chi.Mux) {

	// Global middleware. We cann add middleware to a route by using r.Use.
	// Global middleware means this is applied all the time, i.e., to all
	// endpoints we make.
	r.Use(chimiddle.StripSlashes) // Prebuilt function. Trailing slashes are ignored.

	// Now setting up our route. Takes in the path /accounut and anonymous function
	// which takes our chi router as a parameter.
	r.Route("/account", func(router chi.Router) {

		// Middleware for /account route. This middleware checks if user is authorised
		// to access this data first.
		// So every request which wants to access an endpoint starting with /account
		// has to pass through this authorisation function first. If the authorisation
		// fails, the function will return an error as a response and the rest of the
		// code will not get executed.
		router.Use(middleware.Authorisation)

		// Endpoint is now at /account/coins
		router.Get("/coins", GetCoinBalance)
	})
	

}
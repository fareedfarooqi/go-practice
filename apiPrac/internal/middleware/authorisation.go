package middleware

import (
	"errors"
	"net/http"
	"goapi/api"
	"goapi/internal/tools"
	log "github.com/sirupsen/logrus"
)

// Custom error.
var UnAuthorisedError = errors.New("invalid username or token.")

// We are using our Authorisation function as middleware so it must
// follow a certain signature, i.e., it must take in and return an
// HTTP handler interface.
func Authorisation(next http.Handler) http.Handler {
	// The ResponseWriter is what we use to construct a response to the
	// caller, for example, set the response body, headers, status code.
	// The request is what contains all the information about the incoming
	// request, for example, headers, payloads, and other information
	// about the HTTP request which came in.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var username string = r.URL.Query().Get("username")
		var token = r.Header.Get("Authorization")
		var err error

		if username == "" || token == "" {
			log.Error(UnAuthorisedError)
			api.RequestErrorHandler(w, UnAuthorisedError)
			return
		}

		var database *tools.DatabaseInterface
		database, err = tools.NewDatabase()

		if err != nil {
			api.InternalErrorHandler(w)
			return
		}

		// Querying DB
		var loginDetails *tools.LoginDetails
		loginDetails = (*database).GetUserLoginDetails(username)

		if (loginDetails == nil || (token != (*loginDetails).AuthToken)) {
			log.Error(UnAuthorisedError)
			api.RequestErrorHandler(w, UnAuthorisedError)
			return
		}
		
		// This calls the next middleware in line or handler function for endpoint 
		// if no middleware left so:
		// Middleware1 --> next.ServeHTTP --> Middleware2 --> ... --> HandlerFunc
		// Authroisation --> next.ServeHTTP --> GetCoinBalance
		next.ServeHTTP(w, r)
	})
}
package api

import (
	"encoding/json"
	"net/http"
)

/*
main.go starts the server
handlers.Handler registers routes
/account/coins is the endpoint
middleware.Authorisation runs before GetCoinBalance
middleware checks username + Authorization header
tools.NewDatabase returns a mock database interface
GetCoinBalance reads query params, gets coin data, returns JSON
api.writeError returns JSON errors
*/
// Coin Balance Params --> represents parameters
// our API endpoint will take. So just requires
// username.
type CoinBalanceParams struct {
	Username string
}

// Coin Balance Response --> outlines a successful
// response from the server, containing the status
// code and the account balance.
type CoinBalanceResponse struct {
	// Success Code, Usually 200
	Code int

	// Account Balance
	Balance int64
}

// Error Response --> representing the response
// returned from when an error occurs.
type Error struct {
	// Error code
	Code int

	// Error message
	Message string
}

// Function used to write an error response to the
// HTTP response writer. Returns error response to 
// the person that called the endpoint.
func writeError(w http.ResponseWriter, message string, code int) {
	resp := Error {
		Code: code,
		Message: message,
	}

	// Setting content type so we wanna return JSON
	w.Header().Set("Content-Type", "application/json")
	
	// Writing error code
	w.WriteHeader(code)

	// We write the error struct out below, which is what the
	// user gets back in the response.
	json.NewEncoder(w).Encode(resp)
}

// These are custom errors.
var (
	RequestErrorHandler = func(w http.ResponseWriter, err error) {
		writeError(w, err.Error(), http.StatusBadRequest)
	}
	InternalErrorHandler = func(w http.ResponseWriter) {
		writeError(w, "An Unexpected Error Occurred.", http.StatusInternalServerError)
	}
)
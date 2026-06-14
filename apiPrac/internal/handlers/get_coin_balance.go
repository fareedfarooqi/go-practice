package handlers

import (
	"encoding/json"
	"net/http"

	"goapi/api"
	"goapi/internal/tools"
	log "github.com/sirupsen/logrus"
	"github.com/gorilla/schema"
)

// Assuming call has gone through Authorisation middleware
// so we just need to grab username from params passed in.
func GetCoinBalance(w http.ResponseWriter, r *http.Request) {
	// To grab username easiest way to do this is to decode
	// parameters into our CoinBalanceParams struct.
	var params = api.CoinBalanceParams{}
	var decoder *schema.Decoder = schema.NewDecoder()
	var err error

	// We can use gorilla/schema package for this calling
	// NewDecoder function. So it grabs the parameters in
	// r.URL.Query() and sets them to the values in struct.
	// So username.
	err = decoder.Decode(&params, r.URL.Query())

	if err != nil {
		log.Error(err)
		api.InternalErrorHandler(w)
		return
	}

	var database *tools.DatabaseInterface
	database, err = tools.NewDatabase()

	if err != nil {
		api.InternalErrorHandler(w)
		return
	}

	var tokenDetails *tools.CoinDetails
	tokenDetails = (*database).GetUserCoins(params.Username)

	if tokenDetails == nil {
		log.Error(err)
		api.InternalErrorHandler(w)
		return
	}

	// Setting value to our response struct.
	var response = api.CoinBalanceResponse {
		Balance: (*tokenDetails).Coins,
		Code: http.StatusOK,
	}
	
	// Writing it to our response writer.
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)
	
	if err != nil {
		log.Error(err)
		api.InternalErrorHandler(w)
		return
	}
}
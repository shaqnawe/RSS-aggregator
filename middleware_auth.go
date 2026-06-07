package main

import (
	"fmt"
	"net/http"

	"github.com/shaqnawe/rssagg/internal/auth"
	"github.com/shaqnawe/rssagg/internal/database"
)

// authedhandler is the signature for a handler that requires authentication.
// It's like http.HandlerFunc but takes an extra database.User — the resolved
// caller — so authed handlers don't each have to re-do the auth lookup.
type authedhandler func(http.ResponseWriter, *http.Request, database.User)

// middlewareAuth adapts an authedhandler into a standard http.HandlerFunc so
// it can be registered on the router. This is the "middleware" / decorator
// pattern: it returns a closure that runs the auth checks first, and only
// calls the wrapped handler if a valid user is found.
func (apiCfg *apiConfig) middlewareAuth(handler authedhandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Pull the API key out of the Authorization header.
		apiKey, err := auth.GetAPIKeyFromHeader(r.Header)
		if err != nil {
			respondWithError(w, 403, fmt.Sprintf("Unauthorized: %v", err))
			return
		}
		// Look the key up to a user; an error here means no such user.
		user, err := apiCfg.DB.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("User not found: %v", err))
			return
		}
		// Auth passed — hand control to the real handler with the user.
		handler(w, r, user)
	}
}

package main

import "net/http"

// handlerError always responds with a 400 error. It exists to test that the
// client correctly handles error responses from the API.
func handlerError(w http.ResponseWriter, r *http.Request) {
	respondWithError(w, 400, "Something went wrong")
}

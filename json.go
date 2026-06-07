package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// respondWithError writes a JSON error response: {"error": "..."}. Server-side
// problems (5XX) are also logged. It delegates the actual writing to
// respondWithJSON so all responses share one code path.
func respondWithError(w http.ResponseWriter, code int, message string) {
	if code > 499 {
		log.Printf("Responding with 5XX error: %s", message)
	}
	type errResponse struct {
		Error string `json:"error"`
	}
	respondWithJSON(w, code, errResponse{Error: message})
}

// respondWithJSON marshals payload to JSON and writes it with the given status
// code. payload is interface{} (i.e. any) so it accepts any serializable value.
// Note: header and status MUST be set before w.Write — once you write the body,
// the status is locked in.
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling JSON response: %v", payload)
		w.WriteHeader(500)
		return
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(data)
}

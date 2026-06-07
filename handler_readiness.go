package main

import "net/http"

// handlerReadiness is a public liveness/readiness probe. It always returns
// 200 with an empty JSON object ({}). struct{}{} is an empty anonymous struct
// value — zero memory, marshals to "{}". This is a plain function (no
// *apiConfig receiver) because it needs no dependencies.
func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, 200, struct{}{})
}

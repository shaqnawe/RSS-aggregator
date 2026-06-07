package auth

import (
	"errors"
	"net/http"
	"strings"
)

// GetAPIKeyFromHeader extracts an API key from an HTTP request's headers.
// It expects the Authorization header in the form:
//
//	Authorization: APIKey <the-key>
//
// It returns the key, or an error if the header is missing or malformed.
// This lives in its own internal/auth package so it's reusable and unit-
// testable independent of the HTTP handlers. (Exported = capitalized name.)
func GetAPIKeyFromHeader(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("no authentication information found in request header")
	}
	// Split "APIKey <key>" on the space into exactly two parts.
	vals := strings.Split(val, " ")
	if len(vals) != 2 {
		return "", errors.New("malformed auth header.")
	}
	if vals[0] != "APIKey" {
		return "", errors.New("malformed first part of auth header.")
	}
	return vals[1], nil
}

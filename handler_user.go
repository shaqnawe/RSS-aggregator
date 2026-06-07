package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/shaqnawe/rssagg/internal/database"
)

// handlerCreateUser handles POST /v1/users. It reads {"name": "..."} from the
// request body, inserts a new user (the DB generates the api_key), and returns
// the created user as JSON. Public — this is how a client gets its API key.
func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	// A locally-scoped struct describing the expected JSON body. Declaring it
	// inside the function keeps it private to this handler.
	type parameters struct {
		Name string `json:"name"`
	}
	// Decode the request body (an io.Reader) into params. Decode needs a
	// pointer (&params) so it can write into the struct.
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Invalid request body: %v", err))
		return
	}
	// r.Context() ties the query to the request lifecycle (cancels if the
	// client disconnects). We generate the id/timestamps in Go; the api_key
	// is filled in by the SQL query's default expression.
	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      params.Name,
	})
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error creating user: %v", err))
		return
	}

	// Convert the DB row to the API-facing User struct before sending it out.
	respondWithJSON(w, 201, databaseUserToUser(user))
}

// handlerGetUser handles GET /v1/users. It's an authed handler: middlewareAuth
// has already resolved the API key to a database.User and passes it in, so the
// handler just echoes back the caller's own profile.
func (apiCfg *apiConfig) handlerGetUser(w http.ResponseWriter, r *http.Request, user database.User) {
	respondWithJSON(w, 200, databaseUserToUser(user))
}

// handlerGetPostsForUser handles GET /v1/posts (authed). It returns the most
// recent posts from every feed the caller follows, newest first, capped at 10.
func (apiCfg *apiConfig) handlerGetPostsForUser(w http.ResponseWriter, r *http.Request, user database.User) {
	posts, err := apiCfg.DB.GetPostsForUser(r.Context(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  10, // cap the page size
	})
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Error fetching posts for user: %v", err))
		return
	}
	respondWithJSON(w, 200, databasePostsToPosts(posts))
}

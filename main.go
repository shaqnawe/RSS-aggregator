package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/shaqnawe/rssagg/internal/database"
)

// apiConfig holds dependencies shared across HTTP handlers. Handlers are
// defined as methods on *apiConfig so they can reach the database without
// relying on package-level globals (dependency injection, Go style).
type apiConfig struct {
	DB *database.Queries // generated, type-safe query methods (sqlc)
}

func main() {
	godotenv.Load(".env") // load KEY=VALUE pairs from .env into the process env
	portString := os.Getenv("PORT")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable not set")
	}
	// sql.Open validates arguments but does NOT open a connection yet; the
	// pool connects lazily on first query. "postgres" is registered by the
	// blank-imported lib/pq driver (see the _ import at the top of the file).
	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to open database connection")
	}

	// database.New wraps the *sql.DB in sqlc's *Queries so every query can be
	// called as a method. apiConfig then carries that handle into handlers.
	db := database.New(conn)
	apiCfg := apiConfig{
		DB: db,
	}
	defer conn.Close() // runs when main returns; closes the connection pool

	if portString == "" {
		log.Fatal("PORT environment variable not set")
	}

	// Launch the background scraper in its own goroutine so it runs forever
	// alongside (not blocking) the HTTP server below.
	go startScraping(db, 5, time.Minute)

	// chi is a lightweight, net/http-compatible router. router.Use registers
	// middleware that runs on every request; here, CORS headers for browsers.
	router := chi.NewRouter()
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"}, // Allow all origins for simplicity, adjust as needed
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: false,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	}))

	// All routes live under a /v1 sub-router so the API can version cleanly.
	// Routes wrapped in apiCfg.middlewareAuth require a valid API key; the
	// rest are public. middlewareAuth adapts an authed handler (which also
	// takes a database.User) back into a plain http.HandlerFunc.
	v1Router := chi.NewRouter()
	v1Router.Get("/healthz", handlerReadiness) // public: liveness probe
	v1Router.Get("/error", handlerError)       // public: forces an error (testing)
	v1Router.Post("/users", apiCfg.handlerCreateUser)
	v1Router.Get("/users", apiCfg.middlewareAuth(apiCfg.handlerGetUser))
	v1Router.Post("/feeds", apiCfg.middlewareAuth(apiCfg.handlerCreateFeed))
	v1Router.Get("/feeds", apiCfg.handlerGetFeeds) // public: anyone can browse feeds
	v1Router.Post("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerCreateFeedFollow))
	v1Router.Get("/feed_follows", apiCfg.middlewareAuth(apiCfg.handlerGetFeedFollows))
	v1Router.Delete("/feed_follows/{FeedFollowID}", apiCfg.middlewareAuth(apiCfg.handlerDeleteFeedFollow))
	v1Router.Get("/posts", apiCfg.middlewareAuth(apiCfg.handlerGetPostsForUser))
	router.Mount("/v1", v1Router) // mount the sub-router at the /v1 prefix

	// http.Server with explicit fields (instead of http.ListenAndServe) so we
	// could later set timeouts. Handler is the chi router; Addr is ":PORT".
	srv := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}
	log.Printf("Starting server on port %s", portString)
	// ListenAndServe blocks forever; it only returns on a fatal error.
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

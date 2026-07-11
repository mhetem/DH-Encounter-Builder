package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mhetem/DHEncounters/internal/database"
)

//go:embed templates/*.html
var templateFS embed.FS

type Server struct {
	queries *database.Queries
	pages   map[string]*template.Template
}

var pageFiles = map[string][]string{
	"home":              {"templates/home.html"},
	"adversaries":       {"templates/adversaries.html", "templates/adversary-list.html", "templates/statblock.html"},
	"customadversaries": {"templates/custom-adversaries.html", "templates/custom-adversary-list.html", "templates/statblock.html"},
	"customadversaryform": {"templates/custom-adversary-form.html"},
	"login":             {"templates/login.html"},
	"signup":            {"templates/signup.html"},
}

func parsePages() (map[string]*template.Template, error) {
	pages := make(map[string]*template.Template, len(pageFiles))
	for name, files := range pageFiles {
		files = append([]string{"templates/layout.html"}, files...)
		t, err := template.ParseFS(templateFS, files...)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		pages[name] = t
	}
	return pages, nil
}

func main() {
	ctx := context.Background()
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Could not get env file: %v", err)
	}

	pool, err := pgxpool.New(ctx, os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("unable to create connection pool: %v", err)
	}
	defer pool.Close()

	pages, err := parsePages()
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	srv := &Server{
		queries: database.New(pool),
		pages:   pages,
	}

	authLimiter := newRateLimiter(0.1, 6)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", srv.handleHome)
	mux.HandleFunc("GET /adversaries", srv.handleAdversaries)
	mux.HandleFunc("GET /custom-adversaries", srv.requireAuth(srv.handleCustomAdversaries))
	mux.HandleFunc("GET /custom-adversaries/new", srv.requireAuth(srv.handleNewCustomAdversaryForm))
	mux.HandleFunc("GET /custom-adversaries/{slug}/edit", srv.requireAuth(srv.handleEditCustomAdversaryForm))
	mux.HandleFunc("POST /custom-adversaries", srv.requireAuth(srv.handleAddCustomAdversary))
	mux.HandleFunc("PUT /custom-adversaries/{id}", srv.requireAuth(srv.handleUpdateCustomAdversary))
	mux.HandleFunc("DELETE /custom-adversaries", srv.requireAuth(srv.handleDeleteCustomAdversary))
	mux.HandleFunc("GET /signup", srv.requireGuest(srv.handleSignupPage))
	mux.HandleFunc("POST /signup", authLimiter.middleware(srv.requireGuest(srv.handleSignup)))
	mux.HandleFunc("GET /login", srv.requireGuest(srv.handleLoginPage))
	mux.HandleFunc("POST /login", authLimiter.middleware(srv.requireGuest(srv.handleLogin)))
	mux.HandleFunc("POST /logout", srv.requireAuth(srv.handleLogout))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", srv.withUser(mux)))

}

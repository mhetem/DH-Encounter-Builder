package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mhetem/DHEncounters/internal/database"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

type Server struct {
	db      *pgxpool.Pool
	queries *database.Queries
	pages   map[string]*template.Template
}

var pageFiles = map[string][]string{
	"home":                {"templates/home.html"},
	"adversaries":         {"templates/adversaries.html", "templates/adversary-list.html", "templates/statblock.html"},
	"customadversaries":   {"templates/custom-adversaries.html", "templates/custom-adversary-list.html", "templates/statblock.html"},
	"customadversaryform": {"templates/custom-adversary-form.html"},
	"encounters":          {"templates/encounters.html", "templates/statblock.html"},
	"encounterform":       {"templates/encounter-form.html", "templates/encounter-budget.html", "templates/statblock.html"},
	"parties":             {"templates/parties.html"},
	"partyform":           {"templates/party-form.html"},
	"login":               {"templates/login.html"},
	"signup":              {"templates/signup.html"},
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

	envErr := godotenv.Load()
	setupLogger()
	if envErr != nil {
		slog.Info("no .env file loaded, using environment", "err", envErr)
	}

	pool, err := pgxpool.New(ctx, os.Getenv("DB_URL"))
	if err != nil {
		slog.Error("create connection pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	pages, err := parsePages()
	if err != nil {
		slog.Error("parse templates", "err", err)
		os.Exit(1)
	}

	srv := &Server{
		db:      pool,
		queries: database.New(pool),
		pages:   pages,
	}

	slog.Info("starting server", "addr", ":8080")
	if err := http.ListenAndServe(":8080", logRequests(srv.routes())); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func (s *Server) routes() http.Handler {
	authLimiter := newRateLimiter(0.1, 6)

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServer(http.FS(staticFS)))
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /health", s.handleHealthz)
	mux.HandleFunc("GET /{$}", s.handleHome)
	mux.HandleFunc("GET /adversaries", s.handleAdversaries)
	mux.HandleFunc("GET /custom-adversaries", s.requireAuth(s.handleCustomAdversaries))
	mux.HandleFunc("GET /custom-adversaries/new", s.requireAuth(s.handleNewCustomAdversaryForm))
	mux.HandleFunc("GET /custom-adversaries/{slug}/edit", s.requireAuth(s.handleEditCustomAdversaryForm))
	mux.HandleFunc("POST /custom-adversaries", s.requireAuth(s.handleAddCustomAdversary))
	mux.HandleFunc("PUT /custom-adversaries/{id}", s.requireAuth(s.handleUpdateCustomAdversary))
	mux.HandleFunc("DELETE /custom-adversaries", s.requireAuth(s.handleDeleteCustomAdversary))
	mux.HandleFunc("GET /encounters", s.requireAuth(s.handleEncounters))
	mux.HandleFunc("GET /encounters/export", s.requireAuth(s.handleExportEncounters))
	mux.HandleFunc("GET /encounters/new", s.requireAuth(s.handleNewEncounterForm))
	mux.HandleFunc("GET /encounters/{id}/export", s.requireAuth(s.handleExportEncounter))
	mux.HandleFunc("GET /encounters/{id}/edit", s.requireAuth(s.handleEditEncounterForm))
	mux.HandleFunc("POST /encounters", s.requireAuth(s.handleCreateEncounter))
	mux.HandleFunc("POST /encounters/budget", s.requireAuth(s.handleEncounterBudget))
	mux.HandleFunc("PUT /encounters/{id}", s.requireAuth(s.handleUpdateEncounter))
	mux.HandleFunc("DELETE /encounters/{id}", s.requireAuth(s.handleDeleteEncounter))
	mux.HandleFunc("GET /parties", s.requireAuth(s.handleParties))
	mux.HandleFunc("GET /parties/new", s.requireAuth(s.handleNewPartyForm))
	mux.HandleFunc("GET /parties/{id}/edit", s.requireAuth(s.handleEditPartyForm))
	mux.HandleFunc("POST /parties", s.requireAuth(s.handleCreateParty))
	mux.HandleFunc("PUT /parties/{id}", s.requireAuth(s.handleUpdateParty))
	mux.HandleFunc("DELETE /parties/{id}", s.requireAuth(s.handleDeleteParty))
	mux.HandleFunc("GET /signup", s.requireGuest(s.handleSignupPage))
	mux.HandleFunc("POST /signup", authLimiter.middleware(s.requireGuest(s.handleSignup)))
	mux.HandleFunc("GET /login", s.requireGuest(s.handleLoginPage))
	mux.HandleFunc("POST /login", authLimiter.middleware(s.requireGuest(s.handleLogin)))
	mux.HandleFunc("POST /logout", s.requireAuth(s.handleLogout))

	return s.withUser(mux)
}

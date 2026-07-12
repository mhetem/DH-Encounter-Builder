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

	authLimiter := newRateLimiter(0.1, 6)

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServer(http.FS(staticFS)))
	mux.HandleFunc("GET /healthz", srv.handleHealthz)
	mux.HandleFunc("GET /health", srv.handleHealthz)
	mux.HandleFunc("GET /{$}", srv.handleHome)
	mux.HandleFunc("GET /adversaries", srv.handleAdversaries)
	mux.HandleFunc("GET /custom-adversaries", srv.requireAuth(srv.handleCustomAdversaries))
	mux.HandleFunc("GET /custom-adversaries/new", srv.requireAuth(srv.handleNewCustomAdversaryForm))
	mux.HandleFunc("GET /custom-adversaries/{slug}/edit", srv.requireAuth(srv.handleEditCustomAdversaryForm))
	mux.HandleFunc("POST /custom-adversaries", srv.requireAuth(srv.handleAddCustomAdversary))
	mux.HandleFunc("PUT /custom-adversaries/{id}", srv.requireAuth(srv.handleUpdateCustomAdversary))
	mux.HandleFunc("DELETE /custom-adversaries", srv.requireAuth(srv.handleDeleteCustomAdversary))
	mux.HandleFunc("GET /encounters", srv.requireAuth(srv.handleEncounters))
	mux.HandleFunc("GET /encounters/export", srv.requireAuth(srv.handleExportEncounters))
	mux.HandleFunc("GET /encounters/new", srv.requireAuth(srv.handleNewEncounterForm))
	mux.HandleFunc("GET /encounters/{id}/export", srv.requireAuth(srv.handleExportEncounter))
	mux.HandleFunc("GET /encounters/{id}/edit", srv.requireAuth(srv.handleEditEncounterForm))
	mux.HandleFunc("POST /encounters", srv.requireAuth(srv.handleCreateEncounter))
	mux.HandleFunc("POST /encounters/budget", srv.requireAuth(srv.handleEncounterBudget))
	mux.HandleFunc("PUT /encounters/{id}", srv.requireAuth(srv.handleUpdateEncounter))
	mux.HandleFunc("DELETE /encounters/{id}", srv.requireAuth(srv.handleDeleteEncounter))
	mux.HandleFunc("GET /parties", srv.requireAuth(srv.handleParties))
	mux.HandleFunc("GET /parties/new", srv.requireAuth(srv.handleNewPartyForm))
	mux.HandleFunc("GET /parties/{id}/edit", srv.requireAuth(srv.handleEditPartyForm))
	mux.HandleFunc("POST /parties", srv.requireAuth(srv.handleCreateParty))
	mux.HandleFunc("PUT /parties/{id}", srv.requireAuth(srv.handleUpdateParty))
	mux.HandleFunc("DELETE /parties/{id}", srv.requireAuth(srv.handleDeleteParty))
	mux.HandleFunc("GET /signup", srv.requireGuest(srv.handleSignupPage))
	mux.HandleFunc("POST /signup", authLimiter.middleware(srv.requireGuest(srv.handleSignup)))
	mux.HandleFunc("GET /login", srv.requireGuest(srv.handleLoginPage))
	mux.HandleFunc("POST /login", authLimiter.middleware(srv.requireGuest(srv.handleLogin)))
	mux.HandleFunc("POST /logout", srv.requireAuth(srv.handleLogout))

	slog.Info("starting server", "addr", ":8080")
	if err := http.ListenAndServe(":8080", logRequests(srv.withUser(mux))); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

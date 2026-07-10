package main

import (
	"context"
	"embed"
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
	tmpl    *template.Template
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

	tmpl, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	srv := &Server{
		queries: database.New(pool),
		tmpl:    tmpl,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /adversaries", srv.handleAdversaries)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}

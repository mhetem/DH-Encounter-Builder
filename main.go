package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mhetem/DHEncounters/internal/database"
)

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

	err = pool.Ping(ctx)
	if err != nil {
		log.Fatalf("unable to reach database: %v", err)
	}
	log.Println("connected to database")

	// Hand the pool to sqlc — this is your query interface
	queries := database.New(pool)

	// queries now used by all your handlers...
	_ = queries
}

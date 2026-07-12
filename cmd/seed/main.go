package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mhetem/DHEncounters/internal/database"
)

type Adversary struct {
	Name           string `json:"name"`
	Tier           string `json:"tier"`
	Type           string `json:"type"`
	Description    string `json:"description"`
	Motives        string `json:"motives"`
	Experiences    string `json:"experiences"`
	Difficulty     string `json:"difficulty"`
	ThresholdMinor string `json:"thresholdMinor"`
	ThresholdMajor string `json:"thresholdMajor"`
	Hp             string `json:"hp"`
	Stress         string `json:"stress"`
	StandardAttack struct {
		Modifier   string `json:"modifier"`
		Name       string `json:"name"`
		Range      string `json:"range"`
		Damage     string `json:"damage"`
		DamageType string `json:"damageType"`
	} `json:"standardAttack"`
	Features []struct {
		Title       string `json:"title"`
		Type        string `json:"type"`
		Description string `json:"description"`
	} `json:"features"`
}

func (a Adversary) validate() []string {
	var p []string
	if a.Name == "" {
		p = append(p, "name empty")
	}
	if a.Type == "" {
		p = append(p, "type empty")
	}
	if a.Difficulty == "" {
		p = append(p, "difficulty empty")
	}
	if a.Hp == "" {
		p = append(p, "hp empty")
	}
	if a.Stress == "" {
		p = append(p, "stress empty")
	}
	if _, err := strconv.Atoi(a.Tier); err != nil {
		p = append(p, fmt.Sprintf("tier %q not a number", a.Tier))
	}
	return p
}

func main() {
	path := "data/adversaries.json"
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file loaded, using environment: %v", err)
	}

	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("read %s: %v", path, err)
	}

	var adversaries map[string]Adversary
	if err := json.Unmarshal(raw, &adversaries); err != nil {
		log.Fatalf("parse json: %v", err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping: %v", err)
	}

	q := database.New(pool)

	var seeded, skipped int
	for slug, a := range adversaries {
		if problems := a.validate(); len(problems) > 0 {
			skipped++
			log.Printf("SKIP %-28s %v", slug, problems)
			continue
		}

		tier, _ := strconv.Atoi(a.Tier)

		attackJSON, err := json.Marshal(a.StandardAttack)
		if err != nil {
			skipped++
			log.Printf("SKIP %-28s marshal standardAttack: %v", slug, err)
			continue
		}
		featuresJSON, err := json.Marshal(a.Features)
		if err != nil {
			skipped++
			log.Printf("SKIP %-28s marshal features: %v", slug, err)
			continue
		}

		if err := q.UpsertAdversary(ctx, database.UpsertAdversaryParams{
			Slug:           slug,
			Name:           a.Name,
			Tier:           int32(tier),
			Type:           a.Type,
			Description:    a.Description,
			Motives:        a.Motives,
			Experiences:    a.Experiences,
			Difficulty:     a.Difficulty,
			ThresholdMinor: a.ThresholdMinor,
			ThresholdMajor: a.ThresholdMajor,
			Hp:             a.Hp,
			Stress:         a.Stress,
			StandardAttack: attackJSON,
			Features:       featuresJSON,
		}); err != nil {
			skipped++
			log.Printf("SKIP %-28s insert: %v", slug, err)
			continue
		}
		seeded++
	}

	log.Printf("done: %d seeded, %d skipped, %d total", seeded, skipped, len(adversaries))
}

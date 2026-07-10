package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/mhetem/DHEncounters/internal/database"
)

func (s *Server) handleAdversaries(w http.ResponseWriter, r *http.Request) {

	tier := 0
	if t := r.URL.Query().Get("tier"); t != "" {
		if parsed, err := strconv.Atoi(t); err == nil {
			tier = parsed
		}
	}
	adversaryType := r.URL.Query().Get("type")
	if adversaryType == "" {
		adversaryType = "All"
	}

	rows, err := s.queries.ShowAllAdversaries(r.Context(), database.ShowAllAdversariesParams{
		Tier:    int32(tier),
		Type:    adversaryType,
		Column3: "name",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	views := make([]AdversaryView, 0, len(rows))

	for _, row := range rows {
		v, err := toAdversaryView(row)
		if err != nil {
			log.Printf("view: %v", err)
			continue
		}
		views = append(views, v)
	}

	data := map[string]any{
		"Adversaries": views,
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := s.tmpl.ExecuteTemplate(w, "adversary-list", data); err != nil {
			log.Printf("render fragment: %v", err)
		}
		return
	}

	if err := s.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("render page: %v", err)
	}
}

package main

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/mhetem/DHEncounters/internal/database"
)

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "home", nil)
}

func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.db.Ping(ctx); err != nil {
		http.Error(w, "db unavailable", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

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
		s.serverError(w, r, err)
		return
	}

	views := make([]AdversaryView, 0, len(rows))

	for _, row := range rows {
		v, err := toAdversaryView(row)
		if err != nil {
			slog.Error("build adversary view", "err", err)
			continue
		}
		views = append(views, v)
	}

	data := map[string]any{
		"Adversaries": views,
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := s.pages["adversaries"].ExecuteTemplate(w, "adversary-list", data); err != nil {
			slog.Error("render fragment", "err", err)
		}
		return
	}

	s.render(w, r, "adversaries", data)
}

package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/mhetem/DHEncounters/internal/database"
)

type partyForm struct {
	Name string
	Size int32
	Tier int32
}

func parsePartyForm(r *http.Request) (partyForm, error) {
	if err := r.ParseForm(); err != nil {
		return partyForm{}, fmt.Errorf("parse form: %w", err)
	}

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		return partyForm{}, fmt.Errorf("name is required")
	}

	size, err := strconv.Atoi(r.FormValue("size"))
	if err != nil || size < 1 {
		return partyForm{}, fmt.Errorf("number of players must be a positive number")
	}

	tier, err := strconv.Atoi(r.FormValue("tier"))
	if err != nil || tier < 1 {
		return partyForm{}, fmt.Errorf("tier must be a number")
	}

	return partyForm{Name: name, Size: int32(size), Tier: int32(tier)}, nil
}

func (s *Server) handleParties(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	parties, err := s.queries.ListParties(r.Context(), user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.render(w, r, "parties", map[string]any{"Parties": parties})
}

func (s *Server) handleNewPartyForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "partyform", map[string]any{
		"Party":   database.Party{},
		"Action":  "/parties",
		"Editing": false,
	})
}

func (s *Server) handleCreateParty(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	form, err := parsePartyForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := s.queries.CreateParty(r.Context(), database.CreatePartyParams{
		UserID: user.ID,
		Name:   form.Name,
		Size:   form.Size,
		Tier:   form.Tier,
	}); err != nil {
		log.Printf("create party: %v", err)
		http.Error(w, "could not create party", http.StatusInternalServerError)
		return
	}

	htmxRedirect(w, r, "/parties")
}

func (s *Server) handleEditPartyForm(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	party, err := s.queries.GetParty(r.Context(), database.GetPartyParams{
		ID:     int32(id),
		UserID: user.ID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "party not found", http.StatusNotFound)
			return
		}
		log.Printf("get party: %v", err)
		http.Error(w, "could not load party", http.StatusInternalServerError)
		return
	}

	s.render(w, r, "partyform", map[string]any{
		"Party":   party,
		"Action":  fmt.Sprintf("/parties/%d", party.ID),
		"Editing": true,
	})
}

func (s *Server) handleUpdateParty(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	form, err := parsePartyForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := s.queries.UpdateParty(r.Context(), database.UpdatePartyParams{
		ID:     int32(id),
		UserID: user.ID,
		Name:   form.Name,
		Size:   form.Size,
		Tier:   form.Tier,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "party not found", http.StatusNotFound)
			return
		}
		log.Printf("update party: %v", err)
		http.Error(w, "could not update party", http.StatusInternalServerError)
		return
	}

	htmxRedirect(w, r, "/parties")
}

func (s *Server) handleDeleteParty(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := s.queries.DeleteParty(r.Context(), database.DeletePartyParams{
		ID:     int32(id),
		UserID: user.ID,
	}); err != nil {
		log.Printf("delete party: %v", err)
		http.Error(w, "could not delete party", http.StatusInternalServerError)
		return
	}

	// Empty 200: the delete button swaps the party card out via outerHTML.
	w.WriteHeader(http.StatusOK)
}

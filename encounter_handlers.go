package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mhetem/DHEncounters/internal/database"
)

func (s *Server) handleEncounters(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := s.queries.ShowAllEncounters(r.Context(), user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	views := make([]EncounterView, 0, len(rows))
	for _, e := range rows {
		v, err := toEncounterView(e)
		if err != nil {
			log.Printf("encounter view: %v", err)
			continue
		}
		views = append(views, v)
	}

	s.render(w, r, "encounters", map[string]any{"Encounters": views})
}

func (s *Server) renderEncounterForm(w http.ResponseWriter, r *http.Request, user database.User, extra map[string]any) {
	official, err := s.queries.ShowAllAdversaries(r.Context(), database.ShowAllAdversariesParams{
		Tier:    0,
		Type:    "All",
		Column3: "name",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	custom, err := s.queries.ShowAllCustomAdversaries(r.Context(), database.ShowAllCustomAdversariesParams{
		Tier:    0,
		Type:    "All",
		UserID:  user.ID,
		Column4: "name",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	officialViews := make([]AdversaryView, 0, len(official))
	for _, a := range official {
		v, err := toAdversaryView(a)
		if err != nil {
			log.Printf("view: %v", err)
			continue
		}
		officialViews = append(officialViews, v)
	}

	customViews := make([]AdversaryView, 0, len(custom))
	for _, a := range custom {
		v, err := toCustomAdversaryView(a)
		if err != nil {
			log.Printf("view: %v", err)
			continue
		}
		customViews = append(customViews, v)
	}

	parties, err := s.queries.ListParties(r.Context(), user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Name":            "",
		"Action":          "/encounters",
		"Editing":         false,
		"Official":        officialViews,
		"Custom":          customViews,
		"OfficialCounts":  map[int32]int{},
		"CustomCounts":    map[int32]int{},
		"Parties":         parties,
		"SelectedPartyID": int32(0),
		"Difficulty":      "standard",
		"Budget":          BudgetSummary{},
	}
	for k, v := range extra {
		data[k] = v
	}
	s.render(w, r, "encounterform", data)
}

func (s *Server) handleNewEncounterForm(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.renderEncounterForm(w, r, user, nil)
}

func (s *Server) handleEditEncounterForm(w http.ResponseWriter, r *http.Request) {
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

	e, err := s.queries.GetEncounter(r.Context(), database.GetEncounterParams{
		ID:     int32(id),
		UserID: user.ID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "encounter not found", http.StatusNotFound)
			return
		}
		log.Printf("get encounter: %v", err)
		http.Error(w, "could not load encounter", http.StatusInternalServerError)
		return
	}

	view, err := toEncounterView(e)
	if err != nil {
		log.Printf("encounter view: %v", err)
		http.Error(w, "could not load encounter", http.StatusInternalServerError)
		return
	}

	officialCounts := map[int32]int{}
	customCounts := map[int32]int{}
	for _, a := range view.Adversaries {
		if a.Source == "custom" {
			customCounts[a.ID] = a.Count
		} else {
			officialCounts[a.ID] = a.Count
		}
	}

	var selectedPartyID int32
	if e.PartyID.Valid {
		selectedPartyID = e.PartyID.Int32
	}

	s.renderEncounterForm(w, r, user, map[string]any{
		"Name":            view.Name,
		"Action":          fmt.Sprintf("/encounters/%d", e.ID),
		"Editing":         true,
		"OfficialCounts":  officialCounts,
		"CustomCounts":    customCounts,
		"SelectedPartyID": selectedPartyID,
	})
}

func (s *Server) buildEncounterAdversaries(r *http.Request, user database.User) ([]EncounterAdversary, error) {
	officialCounts, customCounts := parseEncounterPicks(r)

	var entries []EncounterAdversary

	if len(officialCounts) > 0 {
		rows, err := s.queries.GetByIDs(r.Context(), mapKeys(officialCounts))
		if err != nil {
			return nil, err
		}
		for _, a := range rows {
			v, err := toAdversaryView(a)
			if err != nil {
				log.Printf("view: %v", err)
				continue
			}
			entries = append(entries, EncounterAdversary{
				Count:         officialCounts[a.ID],
				Source:        "official",
				AdversaryView: v,
			})
		}
	}

	if len(customCounts) > 0 {
		rows, err := s.queries.GetCustomByIDs(r.Context(), database.GetCustomByIDsParams{
			Column1: mapKeys(customCounts),
			UserID:  user.ID,
		})
		if err != nil {
			return nil, err
		}
		for _, a := range rows {
			v, err := toCustomAdversaryView(a)
			if err != nil {
				log.Printf("view: %v", err)
				continue
			}
			entries = append(entries, EncounterAdversary{
				Count:         customCounts[a.ID],
				Source:        "custom",
				AdversaryView: v,
			})
		}
	}

	return entries, nil
}

func encounterName(r *http.Request) string {
	if name := strings.TrimSpace(r.FormValue("encounter_name")); name != "" {
		return name
	}
	return "Untitled encounter"
}

// partyFromForm resolves the selected party_id, scoped to the user, so a
// foreign or missing party id resolves to (zero, false) rather than leaking or
// erroring.
func (s *Server) partyFromForm(r *http.Request, user database.User) (database.Party, bool) {
	partyID, _ := strconv.Atoi(r.FormValue("party_id"))
	if partyID < 1 {
		return database.Party{}, false
	}
	party, err := s.queries.GetParty(r.Context(), database.GetPartyParams{
		ID:     int32(partyID),
		UserID: user.ID,
	})
	if err != nil {
		return database.Party{}, false
	}
	return party, true
}

func (s *Server) handleEncounterBudget(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	party, ok := s.partyFromForm(r, user)
	if !ok {
		// No party selected (or not the user's): prompt to pick one.
		if err := s.pages["encounterform"].ExecuteTemplate(w, "budget", BudgetSummary{}); err != nil {
			log.Printf("render budget: %v", err)
		}
		return
	}

	settings := EncounterSettings{
		PartySize:  int(party.Size),
		PartyTier:  int(party.Tier),
		Difficulty: r.FormValue("difficulty"),
	}

	picks, err := s.buildEncounterAdversaries(r, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	summary := computeBudget(settings, picks)
	if err := s.pages["encounterform"].ExecuteTemplate(w, "budget", summary); err != nil {
		log.Printf("render budget: %v", err)
	}
}

func (s *Server) handleCreateEncounter(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	party, ok := s.partyFromForm(r, user)
	if !ok {
		http.Error(w, "select a valid party", http.StatusBadRequest)
		return
	}

	entries, err := s.buildEncounterAdversaries(r, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(entries) == 0 {
		http.Error(w, "select at least one adversary", http.StatusBadRequest)
		return
	}

	payload, err := json.Marshal(entries)
	if err != nil {
		http.Error(w, "could not encode encounter", http.StatusInternalServerError)
		return
	}

	if _, err := s.queries.CreateEncounter(r.Context(), database.CreateEncounterParams{
		EncounterName: encounterName(r),
		Adversaries:   payload,
		UserID:        user.ID,
		PartyID:       pgtype.Int4{Int32: party.ID, Valid: true},
	}); err != nil {
		log.Printf("create encounter: %v", err)
		http.Error(w, "could not create encounter", http.StatusInternalServerError)
		return
	}

	htmxRedirect(w, r, "/encounters")
}

func (s *Server) handleUpdateEncounter(w http.ResponseWriter, r *http.Request) {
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

	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	party, ok := s.partyFromForm(r, user)
	if !ok {
		http.Error(w, "select a valid party", http.StatusBadRequest)
		return
	}

	entries, err := s.buildEncounterAdversaries(r, user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if len(entries) == 0 {
		http.Error(w, "select at least one adversary", http.StatusBadRequest)
		return
	}

	payload, err := json.Marshal(entries)
	if err != nil {
		http.Error(w, "could not encode encounter", http.StatusInternalServerError)
		return
	}

	if _, err := s.queries.UpdateEncounter(r.Context(), database.UpdateEncounterParams{
		ID:            int32(id),
		UserID:        user.ID,
		EncounterName: encounterName(r),
		Adversaries:   payload,
		PartyID:       pgtype.Int4{Int32: party.ID, Valid: true},
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "encounter not found", http.StatusNotFound)
			return
		}
		log.Printf("update encounter: %v", err)
		http.Error(w, "could not update encounter", http.StatusInternalServerError)
		return
	}

	htmxRedirect(w, r, "/encounters")
}

func (s *Server) handleDeleteEncounter(w http.ResponseWriter, r *http.Request) {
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

	if err := s.queries.DeleteEncounter(r.Context(), database.DeleteEncounterParams{
		ID:     int32(id),
		UserID: user.ID,
	}); err != nil {
		log.Printf("delete encounter: %v", err)
		http.Error(w, "could not delete encounter", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func parseEncounterPicks(r *http.Request) (official, custom map[int32]int) {
	official = map[int32]int{}
	custom = map[int32]int{}

	for key, vals := range r.Form {
		var target map[int32]int
		var prefix string
		switch {
		case strings.HasPrefix(key, "qty_official_"):
			target, prefix = official, "qty_official_"
		case strings.HasPrefix(key, "qty_custom_"):
			target, prefix = custom, "qty_custom_"
		default:
			continue
		}

		count, err := strconv.Atoi(strings.TrimSpace(vals[0]))
		if err != nil || count <= 0 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimPrefix(key, prefix))
		if err != nil {
			continue
		}
		target[int32(id)] = count
	}

	return official, custom
}

func mapKeys(m map[int32]int) []int32 {
	keys := make([]int32, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

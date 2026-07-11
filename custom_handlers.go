package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mhetem/DHEncounters/internal/database"
)

func (s *Server) handleCustomAdversaries(w http.ResponseWriter, r *http.Request) {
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

	user, ok := userFromContext(r)
	if !ok {
		log.Println("could not get user")
		return
	}

	rows, err := s.queries.ShowAllCustomAdversaries(r.Context(), database.ShowAllCustomAdversariesParams{
		Tier:    int32(tier),
		Type:    adversaryType,
		UserID:  user.ID,
		Column4: "name",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	views := make([]AdversaryView, 0, len(rows))

	for _, row := range rows {
		v, err := toCustomAdversaryView(row)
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
		if err := s.pages["customadversaries"].ExecuteTemplate(w, "custom-adversary-list", data); err != nil {
			log.Printf("render fragment: %v", err)
		}
		return
	}

	s.render(w, r, "customadversaries", data)

}

type customAdversaryForm struct {
	Name           string
	Tier           int32
	Type           string
	Description    string
	Motives        string
	Experiences    string
	Difficulty     string
	ThresholdMinor string
	ThresholdMajor string
	Hp             string
	Stress         string
	StandardAttack []byte
	Features       []byte
}

func parseCustomAdversaryForm(r *http.Request) (customAdversaryForm, error) {
	if err := r.ParseForm(); err != nil {
		return customAdversaryForm{}, fmt.Errorf("parse form: %w", err)
	}

	f := customAdversaryForm{
		Name:           strings.TrimSpace(r.FormValue("name")),
		Type:           r.FormValue("type"),
		Description:    r.FormValue("description"),
		Motives:        r.FormValue("motives"),
		Experiences:    r.FormValue("experiences"),
		Difficulty:     r.FormValue("difficulty"),
		ThresholdMinor: r.FormValue("threshold_minor"),
		ThresholdMajor: r.FormValue("threshold_major"),
		Hp:             r.FormValue("hp"),
		Stress:         r.FormValue("stress"),
	}

	if f.Name == "" {
		return f, fmt.Errorf("name is required")
	}

	tier, err := strconv.Atoi(r.FormValue("tier"))
	if err != nil {
		return f, fmt.Errorf("tier must be a number")
	}
	f.Tier = int32(tier)

	attack := AttackView{
		Modifier:   r.FormValue("attack_modifier"),
		Name:       r.FormValue("attack_name"),
		Range:      r.FormValue("attack_range"),
		Damage:     r.FormValue("attack_damage"),
		DamageType: r.FormValue("attack_damage_type"),
	}
	if attack != (AttackView{}) {
		b, err := json.Marshal(attack)
		if err != nil {
			return f, fmt.Errorf("encode attack: %w", err)
		}
		f.StandardAttack = b
	}

	titles := r.Form["feature_title"]
	types := r.Form["feature_type"]
	descs := r.Form["feature_description"]
	var features []FeatureView
	for i, title := range titles {
		title = strings.TrimSpace(title)
		if title == "" {
			continue
		}
		ft := FeatureView{Title: title}
		if i < len(types) {
			ft.Type = types[i]
		}
		if i < len(descs) {
			ft.Description = template.HTML(template.HTMLEscapeString(descs[i]))
		}
		features = append(features, ft)
	}
	if len(features) > 0 {
		b, err := json.Marshal(features)
		if err != nil {
			return f, fmt.Errorf("encode features: %w", err)
		}
		f.Features = b
	}

	return f, nil
}

func htmxRedirect(w http.ResponseWriter, r *http.Request, url string) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", url)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}

func slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	lastHyphen := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastHyphen = false
		default:
			if !lastHyphen && b.Len() > 0 {
				b.WriteByte('-')
				lastHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func (s *Server) handleAddCustomAdversary(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	form, err := parseCustomAdversaryForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slug := fmt.Sprintf("%d-%s", user.ID, slugify(form.Name))

	_, err = s.queries.CreateCustomAdversary(r.Context(), database.CreateCustomAdversaryParams{
		UserID:         user.ID,
		Slug:           slug,
		Name:           form.Name,
		Tier:           form.Tier,
		Type:           form.Type,
		Description:    form.Description,
		Motives:        form.Motives,
		Experiences:    form.Experiences,
		Difficulty:     form.Difficulty,
		ThresholdMinor: form.ThresholdMinor,
		ThresholdMajor: form.ThresholdMajor,
		Hp:             form.Hp,
		Stress:         form.Stress,
		StandardAttack: form.StandardAttack,
		Features:       form.Features,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "you already have an adversary with that name", http.StatusConflict)
			return
		}
		log.Printf("create custom adversary: %v", err)
		http.Error(w, "could not create adversary", http.StatusInternalServerError)
		return
	}

	htmxRedirect(w, r, "/custom-adversaries")
}

func (s *Server) handleUpdateCustomAdversary(w http.ResponseWriter, r *http.Request) {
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

	form, err := parseCustomAdversaryForm(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = s.queries.UpdateCustomAdversary(r.Context(), database.UpdateCustomAdversaryParams{
		ID:             int32(id),
		UserID:         user.ID,
		Name:           form.Name,
		Tier:           form.Tier,
		Type:           form.Type,
		Description:    form.Description,
		Motives:        form.Motives,
		Experiences:    form.Experiences,
		Difficulty:     form.Difficulty,
		ThresholdMinor: form.ThresholdMinor,
		ThresholdMajor: form.ThresholdMajor,
		Hp:             form.Hp,
		Stress:         form.Stress,
		StandardAttack: form.StandardAttack,
		Features:       form.Features,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "adversary not found", http.StatusNotFound)
			return
		}
		log.Printf("update custom adversary: %v", err)
		http.Error(w, "could not update adversary", http.StatusInternalServerError)
		return
	}

	htmxRedirect(w, r, "/custom-adversaries")
}

func (s *Server) handleDeleteCustomAdversary(w http.ResponseWriter, r *http.Request) {
	adversaryName := r.FormValue("name")
	if adversaryName == "" {
		http.Error(w, "name required", http.StatusBadRequest)
		return
	}

	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	err := s.queries.DeleteByName(r.Context(), database.DeleteByNameParams{
		Name:   adversaryName,
		UserID: user.ID,
	})
	if err != nil {
		log.Printf("Could not delete adversary: %v", err)
		http.Error(w, "could not delete adversary", http.StatusInternalServerError)
		return
	}

	rows, err := s.queries.ShowAllCustomAdversaries(r.Context(), database.ShowAllCustomAdversariesParams{
		Tier:    0,
		Type:    "All",
		UserID:  user.ID,
		Column4: "name",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	views := make([]AdversaryView, 0, len(rows))
	for _, row := range rows {
		v, err := toCustomAdversaryView(row)
		if err != nil {
			log.Printf("view: %v", err)
			continue
		}
		views = append(views, v)
	}

	data := map[string]any{"Adversaries": views}
	if err := s.pages["customadversaries"].ExecuteTemplate(w, "custom-adversary-list", data); err != nil {
		log.Printf("render fragment: %v", err)
	}
}

// handleNewCustomAdversaryForm renders the blank create form.
func (s *Server) handleNewCustomAdversaryForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "customadversaryform", map[string]any{
		"Adversary": AdversaryView{},
		"Action":    "/custom-adversaries",
		"Editing":   false,
	})
}

// handleEditCustomAdversaryForm loads one of the user's adversaries by slug and
// renders the form pre-filled, pointing its submit at the update route by id.
func (s *Server) handleEditCustomAdversaryForm(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	row, err := s.queries.GetCustomBySlug(r.Context(), database.GetCustomBySlugParams{
		Slug:   r.PathValue("slug"),
		UserID: user.ID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "adversary not found", http.StatusNotFound)
			return
		}
		log.Printf("get custom adversary: %v", err)
		http.Error(w, "could not load adversary", http.StatusInternalServerError)
		return
	}

	view, err := toCustomAdversaryView(row)
	if err != nil {
		log.Printf("view: %v", err)
		http.Error(w, "could not load adversary", http.StatusInternalServerError)
		return
	}

	s.render(w, r, "customadversaryform", map[string]any{
		"Adversary": view,
		"Action":    fmt.Sprintf("/custom-adversaries/%d", row.ID),
		"Editing":   true,
	})
}

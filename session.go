package main

import (
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mhetem/DHEncounters/internal/auth"
	"github.com/mhetem/DHEncounters/internal/database"
)

const sessionCookieName = "session_token"
const sessionTTL = 7 * 24 * time.Hour

func (s *Server) createSession(w http.ResponseWriter, r *http.Request, userID int32) error {
	token, err := auth.GenerateToken()
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(sessionTTL)
	if _, err := s.queries.CreateSession(r.Context(), database.CreateSessionParams{
		Token:     token,
		UserID:    userID,
		ExpiresAt: pgtype.Timestamp{Time: expiresAt, Valid: true},
	}); err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (s *Server) clearSession(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		_ = s.queries.DeleteSession(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, page string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	if user, ok := s.currentUser(r); ok {
		data["User"] = user
	}
	if err := s.pages[page].ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("render %s: %v", page, err)
	}
}

func (s *Server) currentUser(r *http.Request) (database.User, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return database.User{}, false
	}

	session, err := s.queries.GetSession(r.Context(), cookie.Value)
	if err != nil {
		return database.User{}, false
	}

	user, err := s.queries.GetUserByID(r.Context(), session.UserID)
	if err != nil {
		return database.User{}, false
	}

	return user, true
}

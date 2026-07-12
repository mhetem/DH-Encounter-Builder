package main

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mhetem/DHEncounters/internal/auth"
	"github.com/mhetem/DHEncounters/internal/database"
)

func (s *Server) handleSignupPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "signup", nil)
}

func (s *Server) handleSignup(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username == "" || password == "" {
		s.renderSignupError(w, r, "Username and password are required")
		return
	}

	hashed, err := auth.HashPassword(password)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	user, err := s.queries.CreateUser(r.Context(), database.CreateUserParams{
		Username:       username,
		HashedPassword: hashed,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			s.renderSignupError(w, r, "That username is already taken")
			return
		}
		s.serverError(w, r, err)
		return
	}

	if err := s.createSession(w, r, user.ID); err != nil {
		s.serverError(w, r, err)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) renderSignupError(w http.ResponseWriter, r *http.Request, msg string) {
	w.WriteHeader(http.StatusUnprocessableEntity)
	s.render(w, r, "signup", map[string]any{"Error": msg})
}

func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "login", nil)
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	password := r.FormValue("password")

	user, err := s.queries.GetUserByUsername(r.Context(), username)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.Error("get user", "err", err)
		}
		s.renderLoginError(w, r, "Invalid username or password")
		return
	}

	ok, err := auth.CheckPasswordHash(password, user.HashedPassword)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if !ok {
		s.renderLoginError(w, r, "Invalid username or password")
		return
	}

	if err := s.createSession(w, r, user.ID); err != nil {
		s.serverError(w, r, err)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) renderLoginError(w http.ResponseWriter, r *http.Request, msg string) {
	w.WriteHeader(http.StatusUnprocessableEntity)
	s.render(w, r, "login", map[string]any{"Error": msg})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.clearSession(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

package main

import (
	"log/slog"
	"net/http"
)

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("server error",
		"err", err,
		"method", r.Method,
		"path", r.URL.Path,
	)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func (s *Server) clientError(w http.ResponseWriter, status int, msg string) {
	if msg == "" {
		msg = http.StatusText(status)
	}
	http.Error(w, msg, status)
}

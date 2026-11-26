// Package server is the HTTP API.
//
//	GET    /healthz              liveness + database check (no auth)
//	GET    /v1/me                the authenticated user
//	GET    /v1/words?since=N     word changes after version N, tombstones included
//	GET    /v1/words/{word}      one word
//	PUT    /v1/words/{word}      create or update (last write wins on updated_at)
//	DELETE /v1/words/{word}      delete (leaves a tombstone so other devices sync it)
package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ichbinbekir/foreign7/api/internal/auth"
	"github.com/ichbinbekir/foreign7/api/internal/store"
)

type Server struct {
	pool   *pgxpool.Pool
	q      *store.Queries
	signer *auth.Signer
	log    *slog.Logger
	now    func() time.Time
}

func New(pool *pgxpool.Pool, signer *auth.Signer, log *slog.Logger) *Server {
	return &Server{pool: pool, q: store.New(pool), signer: signer, log: log, now: time.Now}
}

// Handler returns the full HTTP handler with middleware applied.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.Handle("GET /v1/me", s.authenticated(s.me))
	mux.Handle("GET /v1/words", s.authenticated(s.listWords))
	mux.Handle("GET /v1/words/{word}", s.authenticated(s.getWord))
	mux.Handle("PUT /v1/words/{word}", s.authenticated(s.putWord))
	mux.Handle("DELETE /v1/words/{word}", s.authenticated(s.deleteWord))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return s.recoverPanics(s.logRequests(mux))
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		s.log.Error("health check failed", "err", err)
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"id":         u.ID,
		"name":       u.Name,
		"created_at": u.CreatedAt,
	})
}

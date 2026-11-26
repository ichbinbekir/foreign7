package server

import (
	"context"
	"errors"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ichbinbekir/foreign7/api/internal/auth"
	"github.com/ichbinbekir/foreign7/api/internal/store"
)

type ctxKey struct{}

func userFrom(ctx context.Context) store.User {
	return ctx.Value(ctxKey{}).(store.User)
}

// authenticated resolves the bearer token to a user, or answers 401.
//
// The JWT signature is checked first, so forged tokens never reach the database. A valid
// token is then accepted only while its api_tokens row exists (not revoked, user not deleted).
func (s *Server) authenticated(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := auth.FromHeader(r.Header.Get("Authorization"))
		if !ok {
			w.Header().Set("WWW-Authenticate", `Bearer realm="foreign7"`)
			writeError(w, http.StatusUnauthorized, "missing or malformed bearer token")
			return
		}
		claims, err := s.signer.Verify(token)
		if err != nil {
			unauthorized(w)
			return
		}
		user, err := s.q.AuthenticateToken(r.Context(), store.AuthenticateTokenParams{
			TokenID: claims.TokenID,
			UserID:  claims.UserID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			unauthorized(w)
			return
		}
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, user)))
	})
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="foreign7", error="invalid_token"`)
	writeError(w, http.StatusUnauthorized, "invalid token")
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		// Log the matched route ("PUT /v1/words/{word}"), not the path: words are user data.
		// ServeMux sets r.Pattern on this request while routing it.
		route := r.Pattern
		if route == "" || route == "/" {
			route = "unmatched"
		}
		s.log.Info("request",
			"route", route,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "value", v, "stack", string(debug.Stack()))
				writeError(w, http.StatusInternalServerError, "internal error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) internalError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("internal error", "method", r.Method, "path", r.URL.Path, "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}

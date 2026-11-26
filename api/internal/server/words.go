package server

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/ichbinbekir/foreign7/api/internal/store"
)

const (
	maxWordRunes   = 60
	maxNoteRunes   = 2000
	defaultLimit   = 500
	maxLimit       = 1000
	maxClockSkew   = 5 * time.Minute // updated_at may be at most this far in the future
	maxLookupCount = 1_000_000
)

var cefrLevels = []string{"A1", "A2", "B1", "B2", "C1", "C2"}

// wordJSON is the wire format of a word. Dictionary content is deliberately absent:
// clients fetch definitions themselves.
type wordJSON struct {
	Word      string     `json:"word"`
	Headword  string     `json:"headword"`
	Levels    []string   `json:"levels"`
	Lookups   int32      `json:"lookups"`
	Note      string     `json:"note"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Deleted   bool       `json:"deleted"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	Version   int64      `json:"version"`
}

func toJSON(w store.Word) wordJSON {
	levels := w.Levels
	if levels == nil {
		levels = []string{}
	}
	return wordJSON{
		Word:      w.Word,
		Headword:  w.Headword,
		Levels:    levels,
		Lookups:   w.Lookups,
		Note:      w.Note,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
		Deleted:   w.DeletedAt != nil,
		DeletedAt: w.DeletedAt,
		Version:   w.Version,
	}
}

// putWordRequest is the body of PUT /v1/words/{word}.
type putWordRequest struct {
	Headword  string    `json:"headword"`
	Levels    []string  `json:"levels"`
	Lookups   int32     `json:"lookups"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GET /v1/words?since=N&limit=M
func (s *Server) listWords(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	since, err := intParam(r, "since", 0, 0, 1<<62)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	limit, err := intParam(r, "limit", defaultLimit, 1, maxLimit)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Ask for one extra row to know whether another page follows.
	rows, err := s.q.ListWordChanges(r.Context(), store.ListWordChangesParams{
		UserID:  user.ID,
		Since:   since,
		MaxRows: int32(limit + 1),
	})
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	hasMore := len(rows) > int(limit)
	if hasMore {
		rows = rows[:limit]
	}
	words := make([]wordJSON, len(rows))
	cursor := since
	for i, row := range rows {
		words[i] = toJSON(row)
		cursor = row.Version
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"words":    words,
		"cursor":   cursor,
		"has_more": hasMore,
	})
}

// GET /v1/words/{word}
func (s *Server) getWord(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	word, err := wordParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	row, err := s.q.GetWord(r.Context(), store.GetWordParams{UserID: user.ID, Word: word})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.DeletedAt != nil) {
		writeError(w, http.StatusNotFound, "word not found")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toJSON(row))
}

// PUT /v1/words/{word}
//
// 200 with the stored word, or 409 with the current word when the stored updated_at is newer.
func (s *Server) putWord(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	word, err := wordParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req putWordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.validatePut(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	row, err := s.q.UpsertWord(r.Context(), store.UpsertWordParams{
		UserID:    user.ID,
		Word:      word,
		Headword:  req.Headword,
		Levels:    req.Levels,
		Lookups:   req.Lookups,
		Note:      req.Note,
		CreatedAt: req.CreatedAt,
		UpdatedAt: req.UpdatedAt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// The stored version is newer: tell the client what it is.
		current, err := s.q.GetWord(r.Context(), store.GetWordParams{UserID: user.ID, Word: word})
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		writeJSON(w, http.StatusConflict, toJSON(current))
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toJSON(row))
}

// DELETE /v1/words/{word} — idempotent, always 204.
func (s *Server) deleteWord(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	word, err := wordParam(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := s.q.DeleteWord(r.Context(), store.DeleteWordParams{UserID: user.ID, Word: word}); err != nil {
		s.internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- validation

func wordParam(r *http.Request) (string, error) {
	word := r.PathValue("word")
	switch {
	case word == "" || strings.TrimSpace(word) != word:
		return "", errors.New("word must be non-empty without surrounding spaces")
	case !utf8.ValidString(word):
		return "", errors.New("word must be valid UTF-8")
	case utf8.RuneCountInString(word) > maxWordRunes:
		return "", fmt.Errorf("word longer than %d characters", maxWordRunes)
	case strings.ContainsFunc(word, unicode.IsControl):
		return "", errors.New("word contains control characters")
	}
	return word, nil
}

func (s *Server) validatePut(req *putWordRequest) error {
	if req.CreatedAt.IsZero() || req.UpdatedAt.IsZero() {
		return errors.New("created_at and updated_at are required")
	}
	if req.UpdatedAt.After(s.now().Add(maxClockSkew)) {
		return errors.New("updated_at is in the future; check the device clock")
	}
	if req.Lookups < 0 || req.Lookups > maxLookupCount {
		return errors.New("lookups out of range")
	}
	if utf8.RuneCountInString(req.Headword) > maxWordRunes {
		return fmt.Errorf("headword longer than %d characters", maxWordRunes)
	}
	if utf8.RuneCountInString(req.Note) > maxNoteRunes {
		return fmt.Errorf("note longer than %d characters", maxNoteRunes)
	}
	if req.Levels == nil {
		req.Levels = []string{}
	}
	for _, l := range req.Levels {
		if !slices.Contains(cefrLevels, l) {
			return fmt.Errorf("unknown level %q (want one of %s)", l, strings.Join(cefrLevels, ", "))
		}
	}
	slices.Sort(req.Levels)
	req.Levels = slices.Compact(req.Levels)
	return nil
}

func intParam(r *http.Request, name string, def, lo, hi int64) (int64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < lo || v > hi {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", name, lo, hi)
	}
	return v, nil
}

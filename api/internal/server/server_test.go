package server

// Integration tests against a real PostgreSQL. They run only when TEST_DATABASE_URL is set
// (see the Makefile's `test` target and the CI workflow). Each test gets its own schema,
// which is dropped afterwards, so the database itself is left untouched.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ichbinbekir/foreign7/api/internal/auth"
	"github.com/ichbinbekir/foreign7/api/internal/database"
	"github.com/ichbinbekir/foreign7/api/internal/store"
)

type env struct {
	t      *testing.T
	srv    *httptest.Server
	pool   *pgxpool.Pool
	signer *auth.Signer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()

	b := make([]byte, 6)
	_, _ = rand.Read(b)
	schema := "test_" + hex.EncodeToString(b)

	admin, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		_ = admin.Close(context.Background())
	})

	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := database.OpenConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}

	signer, err := auth.NewSigner(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(New(pool, signer, log).Handler())
	t.Cleanup(srv.Close)
	return &env{t: t, srv: srv, pool: pool, signer: signer}
}

const testSecret = "integration-test-secret-0123456789abcdef"

// user creates a user with one token and returns the token.
func (e *env) user(name string) string {
	e.t.Helper()
	u, err := store.New(e.pool).CreateUser(context.Background(), name)
	if err != nil {
		e.t.Fatal(err)
	}
	return e.token(u.ID)
}

// token issues another token for a user and returns it.
func (e *env) token(userID int64) string {
	e.t.Helper()
	row, err := store.New(e.pool).CreateToken(context.Background(), store.CreateTokenParams{UserID: userID})
	if err != nil {
		e.t.Fatal(err)
	}
	token, err := e.signer.Issue(auth.Claims{UserID: userID, TokenID: row.ID}, time.Now())
	if err != nil {
		e.t.Fatal(err)
	}
	return token
}

type response struct {
	status int
	body   []byte
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func (e *env) do(method, path, token string, body any) response {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			rd = strings.NewReader(b)
		default:
			raw, err := json.Marshal(b)
			if err != nil {
				e.t.Fatal(err)
			}
			rd = strings.NewReader(string(raw))
		}
	}
	req, err := http.NewRequest(method, e.srv.URL+path, rd)
	if err != nil {
		e.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return response{status: res.StatusCode, body: raw}
}

func expectStatus(t *testing.T, r response, want int) {
	t.Helper()
	if r.status != want {
		t.Fatalf("status = %d, want %d; body: %s", r.status, want, r.body)
	}
}

func wordBody(updated time.Time, levels ...string) map[string]any {
	return map[string]any{
		"headword":   "overwhelm",
		"levels":     levels,
		"lookups":    2,
		"note":       "",
		"created_at": updated.Add(-time.Hour),
		"updated_at": updated,
	}
}

type listResponse struct {
	Words   []wordJSON `json:"words"`
	Cursor  int64      `json:"cursor"`
	HasMore bool       `json:"has_more"`
}

func TestHealth(t *testing.T) {
	e := newEnv(t)
	expectStatus(t, e.do("GET", "/healthz", "", nil), http.StatusOK)
}

func TestAuth(t *testing.T) {
	e := newEnv(t)
	token := e.user("alice")
	ctx := context.Background()
	q := store.New(e.pool)
	alice, _ := q.GetUserByName(ctx, "alice")

	otherSigner, _ := auth.NewSigner(testSecret + "-other")
	forged, _ := otherSigner.Issue(auth.Claims{UserID: alice.ID, TokenID: 1}, time.Now())
	unknownRow, _ := e.signer.Issue(auth.Claims{UserID: alice.ID, TokenID: 999_999}, time.Now())

	expectStatus(t, e.do("GET", "/v1/me", "", nil), http.StatusUnauthorized)
	expectStatus(t, e.do("GET", "/v1/me", "not-a-jwt", nil), http.StatusUnauthorized)
	expectStatus(t, e.do("GET", "/v1/me", forged, nil), http.StatusUnauthorized)
	expectStatus(t, e.do("GET", "/v1/me", unknownRow, nil), http.StatusUnauthorized)

	r := e.do("GET", "/v1/me", token, nil)
	expectStatus(t, r, http.StatusOK)
	var me struct{ Name string }
	r.decode(t, &me)
	if me.Name != "alice" {
		t.Fatalf("name = %q", me.Name)
	}

	// A token is per device: revoking one leaves the others working.
	second := e.token(alice.ID)
	tokens, _ := q.ListTokens(ctx, alice.ID)
	if _, err := q.DeleteToken(ctx, store.DeleteTokenParams{ID: tokens[0].ID, UserID: alice.ID}); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, e.do("GET", "/v1/me", token, nil), http.StatusUnauthorized)
	expectStatus(t, e.do("GET", "/v1/me", second, nil), http.StatusOK)

	// Deleting the user invalidates its remaining tokens and removes its words.
	expectStatus(t, e.do("PUT", "/v1/words/run", second, wordBody(time.Now().UTC())), http.StatusOK)
	if _, err := q.DeleteUser(ctx, alice.ID); err != nil {
		t.Fatal(err)
	}
	expectStatus(t, e.do("GET", "/v1/me", second, nil), http.StatusUnauthorized)
	var words int
	if err := e.pool.QueryRow(ctx, "SELECT count(*) FROM words").Scan(&words); err != nil || words != 0 {
		t.Fatalf("words left after user delete: %d (err %v)", words, err)
	}
}

func TestWordLifecycle(t *testing.T) {
	e := newEnv(t)
	token := e.user("alice")
	now := time.Now().UTC().Truncate(time.Millisecond)
	path := "/v1/words/" + url.PathEscape("give up")

	// Create.
	r := e.do("PUT", path, token, wordBody(now, "B2", "B1", "B2"))
	expectStatus(t, r, http.StatusOK)
	var created wordJSON
	r.decode(t, &created)
	if created.Word != "give up" || strings.Join(created.Levels, ",") != "B1,B2" || created.Deleted {
		t.Fatalf("created = %+v", created)
	}

	// Read back.
	r = e.do("GET", path, token, nil)
	expectStatus(t, r, http.StatusOK)

	// An older write loses and gets the current state back.
	r = e.do("PUT", path, token, wordBody(now.Add(-time.Minute)))
	expectStatus(t, r, http.StatusConflict)
	var current wordJSON
	r.decode(t, &current)
	if !current.UpdatedAt.Equal(now) {
		t.Fatalf("conflict returned updated_at %v, want %v", current.UpdatedAt, now)
	}

	// A newer write wins and gets a new version.
	r = e.do("PUT", path, token, wordBody(now.Add(time.Second), "C1"))
	expectStatus(t, r, http.StatusOK)
	var updated wordJSON
	r.decode(t, &updated)
	if updated.Version <= created.Version || updated.Levels[0] != "C1" {
		t.Fatalf("updated = %+v", updated)
	}

	// Delete leaves a tombstone that sync reports.
	expectStatus(t, e.do("DELETE", path, token, nil), http.StatusNoContent)
	expectStatus(t, e.do("DELETE", path, token, nil), http.StatusNoContent) // idempotent
	expectStatus(t, e.do("GET", path, token, nil), http.StatusNotFound)

	r = e.do("GET", "/v1/words?since="+itoa(updated.Version), token, nil)
	expectStatus(t, r, http.StatusOK)
	var changes listResponse
	r.decode(t, &changes)
	if len(changes.Words) != 1 || !changes.Words[0].Deleted || changes.Cursor != changes.Words[0].Version {
		t.Fatalf("changes after delete = %+v", changes)
	}

	// Writing it again after the delete brings it back.
	r = e.do("PUT", path, token, wordBody(time.Now().UTC().Add(time.Second)))
	expectStatus(t, r, http.StatusOK)
	var revived wordJSON
	r.decode(t, &revived)
	if revived.Deleted {
		t.Fatalf("revived = %+v", revived)
	}
}

func TestSyncPaging(t *testing.T) {
	e := newEnv(t)
	token := e.user("alice")
	now := time.Now().UTC()
	for _, w := range []string{"a", "b", "c", "d", "e"} {
		expectStatus(t, e.do("PUT", "/v1/words/"+w, token, wordBody(now)), http.StatusOK)
	}

	var got []string
	var cursor int64
	for range 10 {
		r := e.do("GET", "/v1/words?limit=2&since="+itoa(cursor), token, nil)
		expectStatus(t, r, http.StatusOK)
		var page listResponse
		r.decode(t, &page)
		for _, w := range page.Words {
			got = append(got, w.Word)
		}
		cursor = page.Cursor
		if !page.HasMore {
			break
		}
	}
	if strings.Join(got, "") != "abcde" {
		t.Fatalf("synced %v", got)
	}

	// Nothing new since the last cursor.
	r := e.do("GET", "/v1/words?since="+itoa(cursor), token, nil)
	var empty listResponse
	r.decode(t, &empty)
	if len(empty.Words) != 0 || empty.Cursor != cursor || empty.HasMore {
		t.Fatalf("empty page = %+v", empty)
	}
}

func TestUsersAreIsolated(t *testing.T) {
	e := newEnv(t)
	alice := e.user("alice")
	bob := e.user("bob")
	expectStatus(t, e.do("PUT", "/v1/words/secret", alice, wordBody(time.Now().UTC())), http.StatusOK)

	expectStatus(t, e.do("GET", "/v1/words/secret", bob, nil), http.StatusNotFound)
	r := e.do("GET", "/v1/words", bob, nil)
	var list listResponse
	r.decode(t, &list)
	if len(list.Words) != 0 {
		t.Fatalf("bob sees %+v", list.Words)
	}
	// Bob deleting "secret" must not touch Alice's word.
	expectStatus(t, e.do("DELETE", "/v1/words/secret", bob, nil), http.StatusNoContent)
	expectStatus(t, e.do("GET", "/v1/words/secret", alice, nil), http.StatusOK)
}

func TestValidation(t *testing.T) {
	e := newEnv(t)
	token := e.user("alice")
	now := time.Now().UTC()

	tests := []struct {
		name string
		path string
		body any
	}{
		{"unknown level", "/v1/words/run", wordBody(now, "D1")},
		{"future updated_at", "/v1/words/run", wordBody(now.Add(time.Hour))},
		{"missing dates", "/v1/words/run", map[string]any{"headword": "run"}},
		{"unknown field", "/v1/words/run", `{"definition": "copied from a dictionary"}`},
		{"not json", "/v1/words/run", `nope`},
		{"word too long", "/v1/words/" + strings.Repeat("a", 61), wordBody(now)},
		{"padded word", "/v1/words/%20run", wordBody(now)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectStatus(t, e.do("PUT", tt.path, token, tt.body), http.StatusBadRequest)
		})
	}

	expectStatus(t, e.do("GET", "/v1/words?since=-1", token, nil), http.StatusBadRequest)
	expectStatus(t, e.do("GET", "/v1/words?limit=5000", token, nil), http.StatusBadRequest)
}

func TestMigrateIsIdempotent(t *testing.T) {
	e := newEnv(t)
	applied, err := database.Migrate(context.Background(), e.pool)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 0 {
		t.Fatalf("second run applied %v", applied)
	}
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}

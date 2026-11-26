package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret-that-is-long-enough-0123456789"

func signer(t *testing.T, secret string) *Signer {
	t.Helper()
	s, err := NewSigner(secret)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRoundTrip(t *testing.T) {
	s := signer(t, testSecret)
	token, err := s.Issue(Claims{UserID: 7, TokenID: 42}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Verify(token)
	if err != nil {
		t.Fatal(err)
	}
	if got != (Claims{UserID: 7, TokenID: 42}) {
		t.Fatalf("claims = %+v", got)
	}
}

func TestShortSecret(t *testing.T) {
	if _, err := NewSigner("too-short"); err == nil {
		t.Fatal("short secret accepted")
	}
}

func TestRejects(t *testing.T) {
	s := signer(t, testSecret)
	valid, _ := s.Issue(Claims{UserID: 1, TokenID: 1}, time.Now())
	otherKey, _ := signer(t, testSecret+"-other").Issue(Claims{UserID: 1, TokenID: 1}, time.Now())

	sign := func(method jwt.SigningMethod, key any, claims jwt.Claims) string {
		tok, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	good := jwt.RegisteredClaims{
		Issuer: issuer, Audience: jwt.ClaimStrings{audience}, Subject: "1", ID: "1",
		IssuedAt: jwt.NewNumericDate(time.Now()),
	}
	withIssuer, withAudience, noSubject, future := good, good, good, good
	withIssuer.Issuer = "someone-else"
	withAudience.Audience = jwt.ClaimStrings{"other-api"}
	noSubject.Subject = ""
	future.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Hour))

	parts := strings.Split(valid, ".")
	tampered := parts[0] + "." + parts[1] + "x." + parts[2]

	cases := map[string]string{
		"other key":    otherKey,
		"tampered":     tampered,
		"alg none":     sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, good),
		"HS512":        sign(jwt.SigningMethodHS512, []byte(testSecret), good),
		"wrong issuer": sign(jwt.SigningMethodHS256, []byte(testSecret), withIssuer),
		"wrong aud":    sign(jwt.SigningMethodHS256, []byte(testSecret), withAudience),
		"no subject":   sign(jwt.SigningMethodHS256, []byte(testSecret), noSubject),
		"issued later": sign(jwt.SigningMethodHS256, []byte(testSecret), future),
		"garbage":      "not-a-jwt",
		"huge":         strings.Repeat("a", maxTokenBytes+1),
	}
	for name, tok := range cases {
		if _, err := s.Verify(tok); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: err = %v, want ErrInvalidToken", name, err)
		}
	}
}

func TestFromHeader(t *testing.T) {
	tests := []struct {
		header string
		want   string
		ok     bool
	}{
		{"Bearer abc.def.ghi", "abc.def.ghi", true},
		{"bearer abc.def.ghi", "abc.def.ghi", true},
		{"Bearer  abc.def.ghi ", "abc.def.ghi", true},
		{"Basic abc", "", false},
		{"abc.def.ghi", "", false},
		{"Bearer ", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := FromHeader(tt.header)
		if ok != tt.ok || got != tt.want {
			t.Errorf("FromHeader(%q) = %q, %v; want %q, %v", tt.header, got, ok, tt.want, tt.ok)
		}
	}
}

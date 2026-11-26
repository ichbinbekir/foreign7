// Package auth creates and hashes API bearer tokens.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// Prefix makes Foreign7 tokens recognizable (e.g. by secret scanners).
const Prefix = "f7_"

// NewToken returns a new random token and the hash to store for it.
func NewToken() (token string, hash []byte) {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error
	token = Prefix + base64.RawURLEncoding.EncodeToString(b)
	return token, Hash(token)
}

// Hash is what the database stores and looks tokens up by. Tokens are long random values,
// so a plain SHA-256 is enough (no salt or slow hash needed).
func Hash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// FromHeader extracts the token from an "Authorization: Bearer <token>" header value.
func FromHeader(value string) (string, bool) {
	scheme, token, ok := strings.Cut(value, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if !strings.HasPrefix(token, Prefix) || len(token) < len(Prefix)+16 {
		return "", false
	}
	return token, true
}

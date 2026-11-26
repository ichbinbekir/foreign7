// Package auth issues and verifies API bearer tokens.
//
// Tokens are HS256-signed JWTs. "sub" is the user id and "jti" the id of the api_tokens row
// that records the token. The signature is checked here, without touching the database;
// the caller then checks that the row still exists, which is what makes revocation work.
package auth

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer   = "foreign7"
	audience = "foreign7-api"

	// MinSecretBytes is the minimum JWT_SECRET length (HS256 key of at least 256 bits).
	MinSecretBytes = 32
	maxTokenBytes  = 4096
)

var ErrInvalidToken = errors.New("invalid token")

// Claims identify the user and the token record.
type Claims struct {
	UserID  int64
	TokenID int64
}

type Signer struct {
	key []byte
}

// NewSigner returns a Signer for the given secret (JWT_SECRET).
func NewSigner(secret string) (*Signer, error) {
	if len(secret) < MinSecretBytes {
		return nil, fmt.Errorf("JWT_SECRET must be at least %d bytes (e.g. `openssl rand -base64 48`)", MinSecretBytes)
	}
	return &Signer{key: []byte(secret)}, nil
}

// Issue signs a token for a user and token record. Device tokens don't expire; they are
// revoked by deleting their record.
func (s *Signer) Issue(c Claims, now time.Time) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:   issuer,
		Audience: jwt.ClaimStrings{audience},
		Subject:  strconv.FormatInt(c.UserID, 10),
		ID:       strconv.FormatInt(c.TokenID, 10),
		IssuedAt: jwt.NewNumericDate(now),
	})
	return t.SignedString(s.key)
}

// Verify checks the signature, algorithm, issuer and audience and returns the claims.
func (s *Signer) Verify(token string) (Claims, error) {
	if len(token) > maxTokenBytes {
		return Claims{}, ErrInvalidToken
	}
	var rc jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &rc,
		func(*jwt.Token) (any, error) { return s.key, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	userID, err1 := strconv.ParseInt(rc.Subject, 10, 64)
	tokenID, err2 := strconv.ParseInt(rc.ID, 10, 64)
	if err1 != nil || err2 != nil || userID <= 0 || tokenID <= 0 {
		return Claims{}, fmt.Errorf("%w: bad sub or jti", ErrInvalidToken)
	}
	return Claims{UserID: userID, TokenID: tokenID}, nil
}

// FromHeader extracts the token from an "Authorization: Bearer <token>" header value.
func FromHeader(value string) (string, bool) {
	scheme, token, ok := strings.Cut(value, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

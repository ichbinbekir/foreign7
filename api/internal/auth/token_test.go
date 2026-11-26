package auth

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewToken(t *testing.T) {
	a, hashA := NewToken()
	b, _ := NewToken()
	if a == b {
		t.Fatal("two tokens are equal")
	}
	if !strings.HasPrefix(a, Prefix) {
		t.Fatalf("token %q has no prefix", a)
	}
	if !bytes.Equal(hashA, Hash(a)) {
		t.Fatal("returned hash differs from Hash(token)")
	}
	if len(hashA) != 32 {
		t.Fatalf("hash length = %d, want 32", len(hashA))
	}
}

func TestFromHeader(t *testing.T) {
	token, _ := NewToken()
	tests := []struct {
		header string
		ok     bool
	}{
		{"Bearer " + token, true},
		{"bearer " + token, true},
		{"Bearer  " + token + " ", true},
		{"Basic " + token, false},
		{token, false},
		{"Bearer f7_short", false},
		{"Bearer abc" + token, false},
		{"", false},
	}
	for _, tt := range tests {
		got, ok := FromHeader(tt.header)
		if ok != tt.ok {
			t.Errorf("FromHeader(%q) ok = %v, want %v", tt.header, ok, tt.ok)
		}
		if ok && got != token {
			t.Errorf("FromHeader(%q) = %q, want %q", tt.header, got, token)
		}
	}
}

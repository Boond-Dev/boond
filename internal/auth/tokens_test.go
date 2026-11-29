package auth_test

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"regexp"
	"strings"
	"testing"

	"github.com/driftywinds/boond/internal/auth"
)

func TestNewSessionToken(t *testing.T) {
	const count = 64
	seen := make(map[string]struct{}, count)

	for i := 0; i < count; i++ {
		token, hash, err := auth.NewSessionToken()
		if err != nil {
			t.Fatalf("NewSessionToken: %v", err)
		}
		if token == "" {
			t.Fatal("NewSessionToken returned an empty token")
		}
		if _, ok := seen[token]; ok {
			t.Fatalf("NewSessionToken returned duplicate token %q", token)
		}
		seen[token] = struct{}{}

		raw, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil {
			t.Fatalf("token %q is not raw base64url: %v", token, err)
		}
		if len(raw) != 32 {
			t.Errorf("token entropy = %d bytes, want 32", len(raw))
		}
		if len(hash) != 32 {
			t.Errorf("hash length = %d bytes, want 32", len(hash))
		}
		if !bytes.Equal(hash, auth.HashToken(token)) {
			t.Error("returned hash does not match HashToken(token)")
		}
	}
}

func TestHashTokenKnownVector(t *testing.T) {
	const want = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if got := hex.EncodeToString(auth.HashToken("hello")); got != want {
		t.Fatalf("HashToken(hello) = %s, want %s", got, want)
	}
}

func TestNewOpaqueToken(t *testing.T) {
	const count = 32
	seen := make(map[string]struct{}, count)

	for _, prefix := range []string{"rdt_", "rdr_", "rdtest_", ""} {
		for i := 0; i < count; i++ {
			token, hash, err := auth.NewOpaqueToken(prefix)
			if err != nil {
				t.Fatalf("NewOpaqueToken(%q): %v", prefix, err)
			}
			if !strings.HasPrefix(token, prefix) {
				t.Fatalf("token %q does not start with prefix %q", token, prefix)
			}
			if _, ok := seen[token]; ok {
				t.Fatalf("NewOpaqueToken returned duplicate token %q", token)
			}
			seen[token] = struct{}{}

			raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(token, prefix))
			if err != nil {
				t.Fatalf("token suffix of %q is not raw base64url: %v", token, err)
			}
			if len(raw) != 32 {
				t.Errorf("token entropy = %d bytes, want 32", len(raw))
			}
			if len(hash) != 32 {
				t.Errorf("hash length = %d bytes, want 32", len(hash))
			}
			if !bytes.Equal(hash, auth.HashToken(token)) {
				t.Error("returned hash does not match HashToken(token)")
			}
		}
	}
}

func TestNewNumericCode(t *testing.T) {
	for _, digits := range []int{1, 6, 8, 12} {
		code, err := auth.NewNumericCode(digits)
		if err != nil {
			t.Fatalf("NewNumericCode(%d): %v", digits, err)
		}
		if len(code) != digits {
			t.Errorf("NewNumericCode(%d) length = %d, want %d", digits, len(code), digits)
		}
		for _, r := range code {
			if r < '0' || r > '9' {
				t.Errorf("NewNumericCode(%d) contains non-digit %q", digits, r)
			}
		}
	}

	for _, digits := range []int{0, -1, -100} {
		if _, err := auth.NewNumericCode(digits); err == nil {
			t.Errorf("NewNumericCode(%d) returned no error", digits)
		}
	}
}

func TestNewNumericCodeUnique(t *testing.T) {
	seen := make(map[string]struct{}, 200)
	for i := 0; i < 200; i++ {
		code, err := auth.NewNumericCode(12)
		if err != nil {
			t.Fatalf("NewNumericCode: %v", err)
		}
		if _, ok := seen[code]; ok {
			t.Fatalf("duplicate 12-digit code %q", code)
		}
		seen[code] = struct{}{}
	}
}

func TestNewRecoveryCode(t *testing.T) {
	format := regexp.MustCompile(`^[a-z2-7]{4}(-[a-z2-7]{4}){3}$`)
	seen := make(map[string]struct{}, 200)

	for i := 0; i < 200; i++ {
		code, err := auth.NewRecoveryCode()
		if err != nil {
			t.Fatalf("NewRecoveryCode: %v", err)
		}
		if !format.MatchString(code) {
			t.Fatalf("recovery code %q does not match %s", code, format)
		}
		if got := len(strings.ReplaceAll(code, "-", "")); got != 16 {
			t.Errorf("recovery code %q has %d code characters, want 16", code, got)
		}
		if _, ok := seen[code]; ok {
			t.Fatalf("duplicate recovery code %q", code)
		}
		seen[code] = struct{}{}
	}
}

func TestConstantTimeEqualString(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want bool
	}{
		{"identical", "session-token-value", "session-token-value", true},
		{"empty", "", "", true},
		{"different", "session-token-value", "session-token-valuX", false},
		{"different length", "short", "a much longer string", false},
		{"prefix", "token", "token-extra", false},
		{"case", "Token", "token", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := auth.ConstantTimeEqualString(tt.a, tt.b); got != tt.want {
				t.Errorf("ConstantTimeEqualString(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

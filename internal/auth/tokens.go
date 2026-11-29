package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	// sessionTokenBytes is the entropy in a session token: 32 random bytes
	// rendered as unpadded base64url.
	sessionTokenBytes = 32
	// opaqueTokenBytes is the entropy behind API, OAuth and refresh tokens.
	opaqueTokenBytes = 32

	// recovery codes are four groups of four characters drawn from a lowercase
	// base32 alphabet (16 code characters plus three dashes).
	recoveryCodeLength   = 16
	recoveryCodeGroup    = 4
	recoveryCodeAlphabet = "abcdefghijklmnopqrstuvwxyz234567"
)

// NewSessionToken returns a new session token and the SHA-256 hash that should
// be stored server-side. The plaintext token belongs in the client cookie.
func NewSessionToken() (string, []byte, error) {
	random := make([]byte, sessionTokenBytes)
	if _, err := rand.Read(random); err != nil {
		return "", nil, fmt.Errorf("auth: generate session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(random)
	return token, HashToken(token), nil
}

// HashToken returns the SHA-256 digest of token, used for lookup and storage.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// NewOpaqueToken returns a prefixed bearer token and its SHA-256 hash. The
// prefix is prepended verbatim (for example "rdt_" or "rdr_") and is part of
// the hashed value.
func NewOpaqueToken(prefix string) (string, []byte, error) {
	random := make([]byte, opaqueTokenBytes)
	if _, err := rand.Read(random); err != nil {
		return "", nil, fmt.Errorf("auth: generate opaque token: %w", err)
	}
	token := prefix + base64.RawURLEncoding.EncodeToString(random)
	return token, HashToken(token), nil
}

// NewNumericCode returns a cryptographically random decimal code with the
// requested number of digits. Leading zeros are preserved.
func NewNumericCode(digits int) (string, error) {
	if digits <= 0 {
		return "", fmt.Errorf("auth: numeric code digits must be positive, got %d", digits)
	}

	const limit = 250 // largest multiple of 10 that fits in a byte
	code := make([]byte, digits)
	buf := make([]byte, digits)
	for i := 0; i < digits; {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("auth: generate numeric code: %w", err)
		}
		for _, b := range buf {
			if b >= limit {
				continue // reject to avoid modulo bias
			}
			code[i] = '0' + b%10
			i++
			if i == digits {
				break
			}
		}
	}
	return string(code), nil
}

// NewRecoveryCode returns a recovery code such as "abcd-efgh-ijkl-mnop":
// four dash-separated groups of four lowercase base32 characters.
func NewRecoveryCode() (string, error) {
	random := make([]byte, recoveryCodeLength)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("auth: generate recovery code: %w", err)
	}

	groups := recoveryCodeLength / recoveryCodeGroup
	var b strings.Builder
	b.Grow(recoveryCodeLength + groups - 1)
	for i, value := range random {
		if i > 0 && i%recoveryCodeGroup == 0 {
			b.WriteByte('-')
		}
		// 256 is a multiple of the 32-character alphabet, so the low five bits
		// are uniformly distributed.
		b.WriteByte(recoveryCodeAlphabet[value&0x1f])
	}
	return b.String(), nil
}

// ConstantTimeEqualString compares a and b without an early exit on the first
// differing byte. Both inputs are hashed first so unequal lengths do not leak
// through an immediate return.
func ConstantTimeEqualString(a, b string) bool {
	aHash := sha256.Sum256([]byte(a))
	bHash := sha256.Sum256([]byte(b))
	return subtle.ConstantTimeCompare(aHash[:], bHash[:]) == 1
}

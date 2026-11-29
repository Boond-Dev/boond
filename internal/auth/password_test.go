package auth_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/driftywinds/boond/internal/auth"
)

func TestHashPasswordFormat(t *testing.T) {
	hash, err := auth.HashPassword("hunter2")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	const prefix = "$argon2id$v=19$m=65536,t=3,p=2$"
	if !strings.HasPrefix(hash, prefix) {
		t.Fatalf("hash %q does not start with %q", hash, prefix)
	}

	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		t.Fatalf("hash has %d $-separated parts, want 6: %q", len(parts), hash)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		t.Fatalf("decode salt: %v", err)
	}
	if len(salt) != 16 {
		t.Errorf("salt length = %d, want 16", len(salt))
	}

	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		t.Fatalf("decode key: %v", err)
	}
	if len(key) != 32 {
		t.Errorf("key length = %d, want 32", len(key))
	}
}

func TestHashPasswordRoundTrip(t *testing.T) {
	for _, password := range []string{
		"hunter2",
		"correct horse battery staple",
		"pässwörd-with-ünicode",
		"",
	} {
		hash, err := auth.HashPassword(password)
		if err != nil {
			t.Fatalf("HashPassword(%q): %v", password, err)
		}
		if !auth.VerifyPassword(hash, password) {
			t.Errorf("VerifyPassword rejected the correct password %q", password)
		}
	}
}

func TestHashPasswordUniqueSalts(t *testing.T) {
	first, err := auth.HashPassword("same password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	second, err := auth.HashPassword("same password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if first == second {
		t.Fatal("two hashes of the same password are identical; salt is not random")
	}

	firstSalt := strings.Split(first, "$")[4]
	secondSalt := strings.Split(second, "$")[4]
	if firstSalt == secondSalt {
		t.Fatal("two hashes use the same salt")
	}
}

func TestVerifyPasswordWrongPassword(t *testing.T) {
	hash, err := auth.HashPassword("correct password")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if auth.VerifyPassword(hash, "wrong password") {
		t.Fatal("VerifyPassword accepted a wrong password")
	}
	if auth.VerifyPassword(hash, "") {
		t.Fatal("VerifyPassword accepted an empty password for a non-empty one")
	}
}

func TestVerifyPasswordMalformed(t *testing.T) {
	salt := phcBase64(16)
	key := phcBase64(32)

	tests := []struct {
		name string
		hash string
	}{
		{"empty", ""},
		{"plain text", "not-a-password-hash"},
		{"unknown algorithm", fmt.Sprintf("$argon2i$v=19$m=65536,t=3,p=2$%s$%s", salt, key)},
		{"unsupported version", fmt.Sprintf("$argon2id$v=16$m=65536,t=3,p=2$%s$%s", salt, key)},
		{"missing version", fmt.Sprintf("$argon2id$m=65536,t=3,p=2$%s$%s", salt, key)},
		{"missing key", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s", salt)},
		{"empty key", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$", salt)},
		{"extra field", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s$extra", salt, key)},
		{"missing leading separator", fmt.Sprintf("argon2id$v=19$m=65536,t=3,p=2$%s$%s", salt, key)},
		{"zero memory", fmt.Sprintf("$argon2id$v=19$m=0,t=3,p=2$%s$%s", salt, key)},
		{"zero iterations", fmt.Sprintf("$argon2id$v=19$m=65536,t=0,p=2$%s$%s", salt, key)},
		{"zero parallelism", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=0$%s$%s", salt, key)},
		{"missing parallelism", fmt.Sprintf("$argon2id$v=19$m=65536,t=3$%s$%s", salt, key)},
		{"unknown parameter", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2,x=1$%s$%s", salt, key)},
		{"duplicate parameter", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,t=3,p=2$%s$%s", salt, key)},
		{"invalid salt base64", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$!!!!$%s", key)},
		{"invalid key base64", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$!!!!", salt)},
		{"short salt", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", phcBase64(4), key)},
		{"short key", fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=2$%s$%s", salt, phcBase64(8))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if auth.VerifyPassword(tt.hash, "anything") {
				t.Errorf("VerifyPassword accepted malformed hash %q", tt.hash)
			}
		})
	}
}

// TestVerifyPasswordStoredParameters proves verification honours the parameters
// encoded in the hash, which login-time rehashing depends on.
func TestVerifyPasswordStoredParameters(t *testing.T) {
	salt := bytes.Repeat([]byte{0x5a}, 16)
	key := argon2.IDKey([]byte("s3cret"), salt, 1, 32*1024, 1, 32)
	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, 32*1024, 1, 1,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)

	if !auth.VerifyPassword(encoded, "s3cret") {
		t.Fatal("VerifyPassword rejected a hash with different stored parameters")
	}
	if auth.VerifyPassword(encoded, "wrong") {
		t.Fatal("VerifyPassword accepted a wrong password for a custom-parameter hash")
	}
}

// TestDummyVerifyTiming checks that DummyVerify spends work comparable to a real
// verification, so a missing user is not distinguishable by response time.
func TestDummyVerifyTiming(t *testing.T) {
	hash, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	start := time.Now()
	auth.DummyVerify("wrong password")
	dummy := time.Since(start)

	start = time.Now()
	if auth.VerifyPassword(hash, "wrong password") {
		t.Fatal("VerifyPassword accepted a wrong password")
	}
	real := time.Since(start)

	if dummy < real/5 || dummy > real*5 {
		t.Fatalf("DummyVerify took %v but VerifyPassword took %v; expected comparable work", dummy, real)
	}
}

func phcBase64(n int) string {
	return base64.RawStdEncoding.EncodeToString(make([]byte, n))
}

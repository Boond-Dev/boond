// Package auth provides password hashing and opaque token primitives for
// Boond's authentication flows.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters, matching docs/auth-security.md §2: 64 MiB of memory,
// three passes, two lanes, a 16-byte salt and a 32-byte key.
const (
	argon2Memory      uint32 = 64 * 1024 // KiB
	argon2Iterations  uint32 = 3
	argon2Parallelism uint8  = 2
	argon2SaltLength         = 16
	argon2KeyLength   uint32 = 32
)

// Bounds accepted while verifying a stored hash. They keep a corrupt or
// hostile hash from forcing an unbounded Argon2 run.
const (
	argon2MinMemory      uint32 = 8
	argon2MaxMemory      uint32 = 256 * 1024 // 256 MiB
	argon2MaxIterations  uint32 = 16
	argon2MaxParallelism uint8  = 16
	argon2MinSaltLength         = 8
	argon2MaxSaltLength         = 64
	argon2MinKeyLength   uint32 = 16
	argon2MaxKeyLength   uint32 = 64
)

var passwordSlots = func() chan struct{} {
	n := runtime.NumCPU()
	if raw := os.Getenv("BOOND_PASSWORD_CONCURRENCY"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			n = v
		}
	}
	if n > 4 {
		n = 4
	}
	if n < 1 {
		n = 1
	}
	return make(chan struct{}, n)
}()

func passwordSlot() func() {
	passwordSlots <- struct{}{}
	return func() { <-passwordSlots }
}

var (
	errInvalidHash         = errors.New("auth: malformed password hash")
	errIncompatibleVersion = errors.New("auth: unsupported argon2 version")
)

// HashPassword hashes password with Argon2id and returns a PHC string of the
// form $argon2id$v=19$m=65536,t=3,p=2$<salt>$<hash>.
func HashPassword(password string) (string, error) {
	release := passwordSlot()
	defer release()
	salt := make([]byte, argon2SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("auth: generate password salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argon2Iterations, argon2Memory, argon2Parallelism, argon2KeyLength)
	return formatPasswordHash(argon2Memory, argon2Iterations, argon2Parallelism, salt, key), nil
}

// VerifyPassword reports whether password matches the PHC-encoded Argon2id
// hash. The comparison is constant time; malformed hashes verify as false.
func VerifyPassword(hash, password string) bool {
	parsed, err := parsePasswordHash(hash)
	if err != nil {
		return false
	}
	release := passwordSlot()
	defer release()
	key := argon2.IDKey([]byte(password), parsed.salt, parsed.iterations, parsed.memory, parsed.parallelism, uint32(len(parsed.key)))
	return subtle.ConstantTimeCompare(key, parsed.key) == 1
}

// DummyVerify performs the same Argon2id work as VerifyPassword without a real
// hash. Callers use it when an account does not exist so successful and failed
// login attempts take comparable time.
func DummyVerify(password string) {
	release := passwordSlot()
	defer release()
	key := argon2.IDKey([]byte(password), dummySalt[:], argon2Iterations, argon2Memory, argon2Parallelism, argon2KeyLength)
	_ = subtle.ConstantTimeCompare(key, dummyDigest[:])
}

// dummySalt and dummyDigest are fixed, non-secret values used only to give
// DummyVerify something to hash and compare against.
var (
	dummySalt = [argon2SaltLength]byte{
		0x42, 0x6f, 0x6f, 0x6e, 0x64, 0x2d, 0x64, 0x75,
		0x6d, 0x6d, 0x79, 0x2d, 0x73, 0x61, 0x6c, 0x74,
	}
	dummyDigest = [argon2KeyLength]byte{
		0x9e, 0x37, 0x79, 0xb9, 0x7f, 0x4a, 0x7c, 0x15,
		0xc3, 0x2b, 0x8d, 0x41, 0x66, 0x0a, 0xd5, 0x73,
		0x58, 0x21, 0xef, 0x8c, 0x14, 0xa7, 0x93, 0x3d,
		0x62, 0x0b, 0xf1, 0x5e, 0xc9, 0x28, 0x46, 0xba,
	}
)

type argon2Hash struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	salt        []byte
	key         []byte
}

func formatPasswordHash(memory, iterations uint32, parallelism uint8, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		memory,
		iterations,
		parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

func parsePasswordHash(encoded string) (argon2Hash, error) {
	var parsed argon2Hash

	parts := strings.Split(encoded, "$")
	// The leading separator yields an empty first element.
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return parsed, errInvalidHash
	}

	rawVersion, ok := strings.CutPrefix(parts[2], "v=")
	if !ok {
		return parsed, errInvalidHash
	}
	version, err := strconv.ParseUint(rawVersion, 10, 8)
	if err != nil {
		return parsed, errInvalidHash
	}
	if version != argon2.Version {
		return parsed, errIncompatibleVersion
	}

	if err := parseArgon2Params(parts[3], &parsed); err != nil {
		return parsed, err
	}

	salt, err := decodePHCBase64(parts[4])
	if err != nil || len(salt) < argon2MinSaltLength || len(salt) > argon2MaxSaltLength {
		return parsed, errInvalidHash
	}
	key, err := decodePHCBase64(parts[5])
	if err != nil || len(key) < int(argon2MinKeyLength) || len(key) > int(argon2MaxKeyLength) {
		return parsed, errInvalidHash
	}

	parsed.salt = salt
	parsed.key = key
	return parsed, nil
}

func parseArgon2Params(encoded string, dst *argon2Hash) error {
	var haveMemory, haveIterations, haveParallelism bool

	for _, field := range strings.Split(encoded, ",") {
		name, value, ok := strings.Cut(field, "=")
		if !ok {
			return errInvalidHash
		}
		n, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return errInvalidHash
		}

		switch name {
		case "m":
			if haveMemory || n < uint64(argon2MinMemory) || n > uint64(argon2MaxMemory) {
				return errInvalidHash
			}
			haveMemory = true
			dst.memory = uint32(n)
		case "t":
			if haveIterations || n < 1 || n > uint64(argon2MaxIterations) {
				return errInvalidHash
			}
			haveIterations = true
			dst.iterations = uint32(n)
		case "p":
			if haveParallelism || n < 1 || n > uint64(argon2MaxParallelism) {
				return errInvalidHash
			}
			haveParallelism = true
			dst.parallelism = uint8(n)
		default:
			return errInvalidHash
		}
	}

	if !haveMemory || !haveIterations || !haveParallelism {
		return errInvalidHash
	}
	return nil
}

// decodePHCBase64 decodes the unpadded standard base64 used by PHC strings,
// tolerating the padded variant emitted by some libraries.
func decodePHCBase64(encoded string) ([]byte, error) {
	if encoded == "" || strings.ContainsAny(encoded, "\r\n") {
		return nil, errInvalidHash
	}
	if decoded, err := base64.RawStdEncoding.DecodeString(encoded); err == nil {
		return decoded, nil
	}
	return base64.StdEncoding.DecodeString(encoded)
}

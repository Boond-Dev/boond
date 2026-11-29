package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID   int64  `json:"uid"`
	Redirect string `json:"redirect,omitempty"`
	jwt.RegisteredClaims
}

func MintToken(secret []byte, audience string, userID int64, redirect string, ttl time.Duration) (string, string, error) {
	jti, err := randomJTI()
	if err != nil {
		return "", "", err
	}
	now := time.Now()
	claims := Claims{
		UserID:   userID,
		Redirect: redirect,
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{audience},
			Issuer:    "boond",
			Subject:   fmt.Sprint(userID),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        jti,
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(secret)
	return signed, jti, err
}

func VerifyToken(secret []byte, audience, raw string) (*Claims, error) {
	var claims Claims
	tok, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	}, jwt.WithAudience(audience), jwt.WithIssuer("boond"), jwt.WithExpirationRequired(), jwt.WithLeeway(5*time.Second))
	if err != nil || !tok.Valid {
		return nil, errors.New("invalid token")
	}
	if claims.UserID <= 0 || claims.ID == "" {
		return nil, errors.New("invalid claims")
	}
	return &claims, nil
}

func randomJTI() (string, error) {
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Seal encrypts a small secret with AES-GCM using a key derived from the
// server's JWT secret. The output is base64url(nonce||ciphertext).
func Seal(key []byte, plaintext string) (string, error) {
	gcm, err := gcmFor(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.RawURLEncoding.EncodeToString(out), nil
}

func Open(key []byte, sealed string) (string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(sealed)
	if err != nil {
		return "", err
	}
	gcm, err := gcmFor(key)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func gcmFor(key []byte) (cipher.AEAD, error) {
	sum := sha256.Sum256(append([]byte("boond-secret-v1"), key...))
	block, err := aes.NewCipher(sum[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

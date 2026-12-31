// Package auth issues and verifies JWT access tokens and rotating refresh tokens.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type Tokens struct {
	secret []byte
	ttl    time.Duration
}

func NewTokens(secret string, ttl time.Duration) *Tokens { return &Tokens{secret: []byte(secret), ttl: ttl} }

// Access signs a short-lived HS256 access token.
func (t *Tokens) Access(userID int64, role string) (string, time.Time, error) {
	exp := time.Now().Add(t.ttl)
	c := Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{
		Subject: fmt.Sprint(userID), ExpiresAt: jwt.NewNumericDate(exp), IssuedAt: jwt.NewNumericDate(time.Now()), Issuer: "vartique",
	}}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(t.secret)
	return s, exp, err
}

// Parse validates the signature, algorithm and expiry of an access token.
func (t *Tokens) Parse(token string) (*Claims, error) {
	c := &Claims{}
	_, err := jwt.ParseWithClaims(token, c, func(tk *jwt.Token) (any, error) {
		if tk.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return t.secret, nil
	}, jwt.WithIssuer("vartique"), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	return c, nil
}

// NewRefresh returns a random opaque refresh token and its SHA-256 hash for storage.
func NewRefresh() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return
	}
	raw = hex.EncodeToString(b)
	return raw, HashRefresh(raw), nil
}

func HashRefresh(raw string) string { s := sha256.Sum256([]byte(raw)); return hex.EncodeToString(s[:]) }

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(b), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

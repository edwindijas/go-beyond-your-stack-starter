// Package token issues and verifies HS256 access tokens and generates opaque
// tokens (refresh and password reset) using only the standard library.
package token

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Sentinel errors returned by VerifyAccessToken.
var (
	ErrInvalidToken = errors.New("token: invalid token")
	ErrExpiredToken = errors.New("token: expired token")
)

const (
	algHS256       = "HS256"
	opaqueBytes    = 32
	jtiBytes       = 16
	maxTokenLength = 4096
)

var enc = base64.RawURLEncoding

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ,omitempty"`
}

type claims struct {
	Sub string `json:"sub"`
	Iat int64  `json:"iat"`
	Exp *int64 `json:"exp"`
	Jti string `json:"jti"`
}

// Issuer signs and verifies HS256 access tokens.
type Issuer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewIssuer returns an Issuer. A nil now defaults to time.Now.
func NewIssuer(secret []byte, ttl time.Duration, now func() time.Time) *Issuer {
	if now == nil {
		now = time.Now
	}
	return &Issuer{secret: append([]byte(nil), secret...), ttl: ttl, now: now}
}

// IssueAccessToken returns a signed token for userID and its expiry time.
func (i *Issuer) IssueAccessToken(userID string) (string, time.Time, error) {
	if userID == "" {
		return "", time.Time{}, fmt.Errorf("issue access token: empty user id")
	}
	if len(i.secret) == 0 {
		return "", time.Time{}, fmt.Errorf("issue access token: empty secret")
	}
	jti, err := randomString(jtiBytes)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("issue access token: %w", err)
	}
	iat := i.now().UTC()
	exp := iat.Add(i.ttl)
	expUnix := exp.Unix()

	h, err := json.Marshal(header{Alg: algHS256, Typ: "JWT"})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("issue access token: %w", err)
	}
	c, err := json.Marshal(claims{Sub: userID, Iat: iat.Unix(), Exp: &expUnix, Jti: jti})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("issue access token: %w", err)
	}
	signingInput := enc.EncodeToString(h) + "." + enc.EncodeToString(c)
	tok := signingInput + "." + enc.EncodeToString(i.sign(signingInput))
	return tok, time.Unix(expUnix, 0).UTC(), nil
}

// VerifyAccessToken checks the signature, algorithm, expiry and subject and
// returns the user id. Errors wrap ErrInvalidToken or ErrExpiredToken.
func (i *Issuer) VerifyAccessToken(tok string) (string, error) {
	if len(i.secret) == 0 || len(tok) > maxTokenLength {
		return "", ErrInvalidToken
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return "", ErrInvalidToken
	}
	rawHeader, err := enc.DecodeString(parts[0])
	if err != nil {
		return "", ErrInvalidToken
	}
	var h header
	if err := json.Unmarshal(rawHeader, &h); err != nil || h.Alg != algHS256 {
		return "", ErrInvalidToken
	}
	sig, err := enc.DecodeString(parts[2])
	if err != nil {
		return "", ErrInvalidToken
	}
	if !hmac.Equal(sig, i.sign(parts[0]+"."+parts[1])) {
		return "", ErrInvalidToken
	}
	rawClaims, err := enc.DecodeString(parts[1])
	if err != nil {
		return "", ErrInvalidToken
	}
	var c claims
	if err := json.Unmarshal(rawClaims, &c); err != nil {
		return "", ErrInvalidToken
	}
	if c.Sub == "" || c.Exp == nil {
		return "", ErrInvalidToken
	}
	if !i.now().Before(time.Unix(*c.Exp, 0)) {
		return "", ErrExpiredToken
	}
	return c.Sub, nil
}

func (i *Issuer) sign(input string) []byte {
	m := hmac.New(sha256.New, i.secret)
	m.Write([]byte(input))
	return m.Sum(nil)
}

// NewOpaque returns a random 32-byte base64url token and its SHA-256 hash.
// Only the hash should be stored.
func NewOpaque() (raw string, hash []byte, err error) {
	raw, err = randomString(opaqueBytes)
	if err != nil {
		return "", nil, fmt.Errorf("new opaque token: %w", err)
	}
	return raw, Hash(raw), nil
}

// Hash returns the SHA-256 digest of a raw opaque token.
func Hash(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return enc.EncodeToString(b), nil
}

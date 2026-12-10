// Package oauth is the authorization code flow AREA runs with Google and the services: the area_oauth cookie that
// carries the flow between the redirect and the callback, the code exchange with PKCE, and Google's ID token
// check (3.7 OAuth flows). Only this package and internal/services import golang.org/x/oauth2 (3.2, L8).
package oauth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

// CookieName is the cookie of a flow in progress.
const CookieName = "area_oauth"

// CookieTTL is how long a flow may take, from the redirect to the callback.
const CookieTTL = 10 * time.Minute

// The flows.
const (
	FlowSignIn  = "signin"
	FlowLink    = "link"
	FlowConnect = "connect"
)

// ErrBadCookie is a missing, altered or expired area_oauth cookie.
var ErrBadCookie = errors.New("oauth: bad or expired flow cookie")

// FlowState is what the callback needs from the start of the flow. The server keeps it nowhere else.
type FlowState struct {
	State     string    `json:"s"`           // 32 random bytes, base64url: compared with the callback's state
	Verifier  string    `json:"v"`           // the PKCE verifier
	Nonce     string    `json:"n,omitempty"` // Google only: must come back in the ID token
	Flow      string    `json:"f"`           // FlowSignIn, FlowLink or FlowConnect
	Service   string    `json:"svc,omitempty"`
	UserID    uuid.UUID `json:"u,omitzero"` // link and connect: the user who started the flow
	Client    string    `json:"c"`          // web or mobile
	ExpiresAt time.Time `json:"e"`
}

// RandomString gives n random bytes in base64url, for a state or a nonce.
func RandomString(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b) // never fails (crypto/rand)
	return base64.RawURLEncoding.EncodeToString(b)
}

// NewVerifier gives a PKCE verifier: 32 random bytes, base64url (RFC 7636).
func NewVerifier() string { return oauth2.GenerateVerifier() }

// Seal returns the cookie that carries st, encrypted and authenticated with AES-256-GCM: the browser can neither
// read nor change it. key is the cookie key (auth.CookiesKey). st.ExpiresAt is set to now + CookieTTL.
func Seal(key []byte, st FlowState, now time.Time) (*http.Cookie, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	st.ExpiresAt = now.Add(CookieTTL).UTC()
	plain, err := json.Marshal(st)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	_, _ = rand.Read(nonce)
	sealed := aead.Seal(nonce, nonce, plain, []byte(CookieName))
	return cookie(base64.RawURLEncoding.EncodeToString(sealed), int(CookieTTL/time.Second)), nil
}

// Open reads the cookie's value. A value that was altered, sealed with another key, or past its expiry gives
// ErrBadCookie.
func Open(key []byte, value string, now time.Time) (FlowState, error) {
	var st FlowState
	aead, err := newAEAD(key)
	if err != nil {
		return st, err
	}
	sealed, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(sealed) < aead.NonceSize() {
		return st, ErrBadCookie
	}
	plain, err := aead.Open(nil, sealed[:aead.NonceSize()], sealed[aead.NonceSize():], []byte(CookieName))
	if err != nil || json.Unmarshal(plain, &st) != nil || !now.Before(st.ExpiresAt) {
		return FlowState{}, ErrBadCookie
	}
	return st, nil
}

// Cleared expires the cookie. The callback sends it whatever the result.
func Cleared() *http.Cookie { return cookie("", -1) }

func cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
}

func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("oauth: the cookie key must be 32 bytes")
	}
	return cipher.NewGCM(block)
}

package oauth

import (
	"context"
	"crypto/subtle"
	"errors"

	"github.com/coreos/go-oidc/v3/oidc"
)

// Google's OpenID Connect endpoints. They are constants, so the server makes no call to Google at start.
const (
	GoogleIssuer   = "https://accounts.google.com"
	googleAuthURL  = "https://accounts.google.com/o/oauth2/v2/auth"
	googleTokenURL = "https://oauth2.googleapis.com/token" //nolint:gosec // G101: a public endpoint, not a credential
	googleKeysURL  = "https://www.googleapis.com/oauth2/v3/certs"
)

// ErrBadIDToken is an ID token that fails a check: signature, issuer, audience, expiry or nonce (UC-A4 5a).
var ErrBadIDToken = errors.New("oauth: invalid Google ID token")

// Claims is who Google says signed in.
type Claims struct {
	Subject       string // Google's stable id of the account
	Email         string
	EmailVerified bool
}

// Google is sign-in with Google: the code flow, then the ID token check.
type Google struct {
	flow     *Flow
	verifier *oidc.IDTokenVerifier
}

// NewGoogle returns Google sign-in. Google's signing keys are fetched at the first sign-in, then cached.
func NewGoogle(clientID, clientSecret, redirectURL string) *Google {
	flow := NewFlow(clientID, clientSecret, googleAuthURL, googleTokenURL, redirectURL, []string{oidc.ScopeOpenID, "email", "profile"})
	keys := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), flow.http), googleKeysURL)
	return newGoogle(flow, keys, clientID)
}

func newGoogle(flow *Flow, keys oidc.KeySet, clientID string) *Google {
	return &Google{flow: flow, verifier: oidc.NewVerifier(GoogleIssuer, keys, &oidc.Config{ClientID: clientID})}
}

// AuthURL is Google's sign-in page, for this flow's state, PKCE verifier and nonce.
func (g *Google) AuthURL(state, verifier, nonce string) string {
	return g.flow.AuthURL(state, verifier, nonce)
}

// Identify exchanges the code, then checks the ID token: Google's signature, the issuer, the audience (the client
// ID), the expiry, and the nonce of the flow's cookie.
func (g *Google) Identify(ctx context.Context, code, verifier, nonce string) (Claims, error) {
	tok, err := g.flow.Exchange(ctx, code, verifier)
	if err != nil {
		return Claims{}, err
	}
	raw, _ := tok.Extra("id_token").(string)
	if raw == "" {
		return Claims{}, ErrBadIDToken
	}
	id, err := g.verifier.Verify(ctx, raw)
	if err != nil || nonce == "" || subtle.ConstantTimeCompare([]byte(id.Nonce), []byte(nonce)) != 1 {
		return Claims{}, ErrBadIDToken
	}
	var c struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := id.Claims(&c); err != nil || c.Email == "" {
		return Claims{}, ErrBadIDToken
	}
	return Claims{Subject: id.Subject, Email: c.Email, EmailVerified: c.EmailVerified}, nil
}

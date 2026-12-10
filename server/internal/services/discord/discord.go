// Package discord is the Discord service: it posts messages in the channel the user picked when connecting,
// through the webhook Discord creates for AREA. See docs/services/discord.md.
package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lyzer-px/AREA/server/internal/catalog"
)

// BaseURL is Discord's API. The server never sends a credential anywhere else (3.7 Outgoing requests).
const BaseURL = "https://discord.com/api/v10"

// MaxText is Discord's limit for a message, in characters.
const MaxText = 2000

// maxBody bounds what is read of Discord's answers.
const maxBody = 1 << 20

// Service is the Discord service.
type Service struct {
	clientID, clientSecret string
	base                   string
	http                   *http.Client
}

// New returns the Discord service. clientID and clientSecret come from DISCORD_CLIENT_ID and
// DISCORD_CLIENT_SECRET: both empty, the service shows disabled. base is BaseURL, or a test server.
func New(clientID, clientSecret, base string) *Service {
	return &Service{clientID: clientID, clientSecret: clientSecret, base: base, http: &http.Client{
		Timeout: 30 * time.Second,
		// Discord's API never redirects: a redirect is refused, so the webhook token goes nowhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// ID is stored in workflows: never change it.
func (*Service) ID() string                    { return "discord" }
func (*Service) Name() string                  { return "Discord" }
func (*Service) Description() string           { return "Messages in a Discord channel" }
func (*Service) Actions() []catalog.ActionSpec { return nil }

// OAuth asks Discord for a webhook in a channel the user picks (scope webhook.incoming), and for who they are.
func (s *Service) OAuth() *catalog.OAuthSettings {
	return &catalog.OAuthSettings{
		ClientID:     s.clientID,
		ClientSecret: s.clientSecret,
		AuthURL:      "https://discord.com/oauth2/authorize",
		TokenURL:     s.base + "/oauth2/token",
		Scopes:       []string{"identify", "webhook.incoming"},
		Account:      s.account,
		Revoke:       s.revoke,
	}
}

// Reactions has one REAction, send_message.
func (s *Service) Reactions() []catalog.ReactionSpec {
	return []catalog.ReactionSpec{{
		ID:          "send_message",
		Name:        "Send a message",
		Description: "Posts a message in the connected channel",
		Fields:      []catalog.FieldSpec{{Name: "text", Type: catalog.String, Required: true}},
		Publishes:   []catalog.KeySpec{{Key: "message_id", Type: catalog.String}},
		Run:         s.sendMessage,
	}}
}

// sendMessage posts text in the webhook's channel. No mention pings anyone: the text comes from other services.
func (s *Service) sendMessage(ctx context.Context, credential string, in catalog.Values) (catalog.Values, error) {
	text, _ := in["text"].(string)
	switch n := utf8.RuneCountInString(text); {
	case strings.TrimSpace(text) == "":
		return nil, &catalog.FieldError{Field: "text", Reason: "required"}
	case n > MaxText:
		return nil, &catalog.FieldError{Field: "text", Reason: "too_long"}
	}
	path, err := webhookPath(credential)
	if err != nil {
		return nil, err
	}
	body, _ := json.Marshal(map[string]any{"content": text, "allowed_mentions": map[string]any{"parse": []string{}}})
	var msg struct {
		ID string `json:"id"`
	}
	if err := s.do(ctx, http.MethodPost, path+"?wait=true", "", body, &msg); err != nil {
		return nil, err
	}
	return catalog.Values{"message_id": msg.ID}, nil
}

// account keeps the webhook as the credential, and reads the user's name. The access token is not kept:
// posting through the webhook needs none.
func (s *Service) account(ctx context.Context, tok catalog.TokenResponse) (catalog.Account, error) {
	hook, _ := tok.Extra("webhook").(map[string]any)
	id, _ := hook["id"].(string)
	token, _ := hook["token"].(string)
	if id == "" || token == "" {
		return catalog.Account{}, errors.New("discord: the token response has no webhook")
	}
	var me struct {
		ID       string `json:"id"`
		Username string `json:"username"`
	}
	if err := s.do(ctx, http.MethodGet, "/users/@me", tok.AccessToken, nil, &me); err != nil {
		return catalog.Account{}, err
	}
	return catalog.Account{ID: me.ID, Name: me.Username, Credential: id + "/" + token}, nil
}

// revoke deletes the webhook. A webhook already deleted, in Discord or by its channel's admins, counts as revoked.
func (s *Service) revoke(ctx context.Context, credential string) error {
	path, err := webhookPath(credential)
	if err != nil {
		return err
	}
	err = s.do(ctx, http.MethodDelete, path, "", nil, nil)
	var se *catalog.ServiceError
	if errors.As(err, &se) && se.Status == http.StatusNotFound {
		return nil
	}
	return err
}

// webhookPath turns the credential "<webhook id>/<webhook token>" into the webhook's path.
func webhookPath(credential string) (string, error) {
	id, token, ok := strings.Cut(credential, "/")
	if !ok || id == "" || token == "" {
		return "", errors.New("discord: malformed credential")
	}
	return "/webhooks/" + url.PathEscape(id) + "/" + url.PathEscape(token), nil
}

// do sends a request to Discord and decodes the answer into out. Its errors never hold the URL, which carries
// the webhook token: a *catalog.ServiceError for a refusal, the cause alone for a failed connection.
func (s *Service) do(ctx context.Context, method, path, bearer string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("discord: bad request")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // *url.Error prints the URL, token included
		}
		return fmt.Errorf("discord: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return fmt.Errorf("discord: reading the answer: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &e) != nil || e.Message == "" {
			e.Message = http.StatusText(resp.StatusCode)
		}
		return &catalog.ServiceError{Service: "discord", Status: resp.StatusCode, Message: e.Message}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return errors.New("discord: unreadable answer")
	}
	return nil
}

// Package github is the GitHub service: it opens issues and comments on them, in the name of the user who
// connected. See docs/services/github.md.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lyzer-px/AREA/server/internal/catalog"
)

// BaseURL is GitHub's API. The server never sends a credential anywhere else (3.7 Outgoing requests).
const BaseURL = "https://api.github.com"

// The pages of GitHub's OAuth flow.
const (
	authURL  = "https://github.com/login/oauth/authorize"
	tokenURL = "https://github.com/login/oauth/access_token" //nolint:gosec // G101: a public endpoint, not a credential
)

// GitHub's limits for an issue's title, and for the body of an issue or a comment, in characters.
const (
	MaxTitle = 256
	MaxBody  = 65536
)

// maxAnswer bounds what is read of GitHub's answers.
const maxAnswer = 1 << 20

// repoPattern is "owner/name". Nothing else reaches the request's path.
var repoPattern = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

// Service is the GitHub service.
type Service struct {
	clientID, clientSecret string
	base                   string
	http                   *http.Client
}

// New returns the GitHub service. clientID and clientSecret come from GITHUB_CLIENT_ID and GITHUB_CLIENT_SECRET:
// both empty, the service shows disabled. base is BaseURL, or a test server.
func New(clientID, clientSecret, base string) *Service {
	return &Service{clientID: clientID, clientSecret: clientSecret, base: base, http: &http.Client{
		Timeout: 30 * time.Second,
		// A redirect is refused, so the token goes nowhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// ID is stored in workflows: never change it.
func (*Service) ID() string          { return "github" }
func (*Service) Name() string        { return "GitHub" }
func (*Service) Description() string { return "Issues and comments in GitHub repositories" }

// Actions is empty until the triggers can watch something else than a time block.
func (*Service) Actions() []catalog.ActionSpec { return nil }

// OAuth asks GitHub for access to the user's repositories (scope repo, which includes the private ones).
func (s *Service) OAuth() *catalog.OAuthSettings {
	return &catalog.OAuthSettings{
		ClientID:     s.clientID,
		ClientSecret: s.clientSecret,
		AuthURL:      authURL,
		TokenURL:     tokenURL,
		Scopes:       []string{"repo"},
		Account:      s.account,
		Revoke:       s.revoke,
	}
}

// Reactions has create_issue and add_comment.
func (s *Service) Reactions() []catalog.ReactionSpec {
	return []catalog.ReactionSpec{{
		ID:          "create_issue",
		Name:        "Create an issue",
		Description: "Opens an issue in a repository (owner/name)",
		Fields: []catalog.FieldSpec{
			{Name: "repository", Type: catalog.String, Required: true},
			{Name: "title", Type: catalog.String, Required: true},
			{Name: "body", Type: catalog.String},
		},
		Publishes: []catalog.KeySpec{
			{Key: "issue_number", Type: catalog.Integer},
			{Key: "issue_url", Type: catalog.String},
		},
		Run: s.createIssue,
	}, {
		ID:          "add_comment",
		Name:        "Comment an issue",
		Description: "Comments an issue or a pull request of a repository (owner/name)",
		Fields: []catalog.FieldSpec{
			{Name: "repository", Type: catalog.String, Required: true},
			{Name: "issue_number", Type: catalog.Integer, Required: true},
			{Name: "body", Type: catalog.String, Required: true},
		},
		Publishes: []catalog.KeySpec{{Key: "comment_url", Type: catalog.String}},
		Run:       s.addComment,
	}}
}

func (s *Service) createIssue(ctx context.Context, token string, in catalog.Values) (catalog.Values, error) {
	repo, err := repoPath(in)
	if err != nil {
		return nil, err
	}
	title, err := text(in, "title", MaxTitle, true)
	if err != nil {
		return nil, err
	}
	body, err := text(in, "body", MaxBody, false)
	if err != nil {
		return nil, err
	}
	var issue struct {
		Number int64  `json:"number"`
		URL    string `json:"html_url"`
	}
	payload := map[string]any{"title": title, "body": body}
	if err := s.do(ctx, http.MethodPost, repo+"/issues", bearer(token), payload, &issue); err != nil {
		return nil, err
	}
	return catalog.Values{"issue_number": issue.Number, "issue_url": issue.URL}, nil
}

func (s *Service) addComment(ctx context.Context, token string, in catalog.Values) (catalog.Values, error) {
	repo, err := repoPath(in)
	if err != nil {
		return nil, err
	}
	number, ok := in["issue_number"].(int64)
	switch {
	case !ok:
		return nil, &catalog.FieldError{Field: "issue_number", Reason: "not_an_integer"}
	case number < 1:
		return nil, &catalog.FieldError{Field: "issue_number", Reason: "too_small"}
	}
	body, err := text(in, "body", MaxBody, true)
	if err != nil {
		return nil, err
	}
	var comment struct {
		URL string `json:"html_url"`
	}
	path := repo + "/issues/" + strconv.FormatInt(number, 10) + "/comments"
	if err := s.do(ctx, http.MethodPost, path, bearer(token), map[string]any{"body": body}, &comment); err != nil {
		return nil, err
	}
	return catalog.Values{"comment_url": comment.URL}, nil
}

// repoPath turns the repository field into the repository's path.
func repoPath(in catalog.Values) (string, error) {
	repo, _ := in["repository"].(string)
	_, name, _ := strings.Cut(repo, "/")
	switch {
	case repo == "":
		return "", &catalog.FieldError{Field: "repository", Reason: "required"}
	case !repoPattern.MatchString(repo), name == ".", name == "..":
		return "", &catalog.FieldError{Field: "repository", Reason: "invalid_repository"}
	}
	return "/repos/" + repo, nil
}

// text reads a text field and checks it before any request.
func text(in catalog.Values, field string, limit int, required bool) (string, error) {
	v, _ := in[field].(string)
	switch {
	case required && strings.TrimSpace(v) == "":
		return "", &catalog.FieldError{Field: field, Reason: "required"}
	case utf8.RuneCountInString(v) > limit:
		return "", &catalog.FieldError{Field: field, Reason: "too_long"}
	}
	return v, nil
}

// account reads who connected. The access token is the credential.
func (s *Service) account(ctx context.Context, tok catalog.TokenResponse) (catalog.Account, error) {
	if tok.AccessToken == "" {
		return catalog.Account{}, errors.New("github: the token response has no access token")
	}
	var me struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	if err := s.do(ctx, http.MethodGet, "/user", bearer(tok.AccessToken), nil, &me); err != nil {
		return catalog.Account{}, err
	}
	return catalog.Account{ID: strconv.FormatInt(me.ID, 10), Name: me.Login, Credential: tok.AccessToken}, nil
}

// revoke removes the user's authorization of AREA. A token GitHub no longer knows counts as revoked.
func (s *Service) revoke(ctx context.Context, credential string) error {
	basic := func(r *http.Request) { r.SetBasicAuth(s.clientID, s.clientSecret) }
	path := "/applications/" + url.PathEscape(s.clientID) + "/grant"
	err := s.do(ctx, http.MethodDelete, path, basic, map[string]any{"access_token": credential}, nil)
	var se *catalog.ServiceError
	if errors.As(err, &se) && se.Status == http.StatusNotFound {
		return nil
	}
	return err
}

func bearer(token string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) }
}

// do sends a request to GitHub and decodes the answer into out. A refusal is a *catalog.ServiceError.
func (s *Service) do(ctx context.Context, method, path string, authorize func(*http.Request), in, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return errors.New("github: bad request")
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.base+path, body)
	if err != nil {
		return errors.New("github: bad request")
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "AREA")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	authorize(req)
	resp, err := s.http.Do(req)
	if err != nil {
		return fmt.Errorf("github: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return fmt.Errorf("github: reading the answer: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &e) != nil || e.Message == "" {
			e.Message = http.StatusText(resp.StatusCode)
		}
		return &catalog.ServiceError{Service: "github", Status: resp.StatusCode, Message: e.Message}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return errors.New("github: unreadable answer")
	}
	return nil
}

package oauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/oauth2"

	"github.com/lyzer-px/AREA/server/internal/catalog"
)

// Flow is the authorization code flow with one provider, with PKCE (S256).
type Flow struct {
	cfg  oauth2.Config
	http *http.Client
}

// NewFlow returns the flow of one provider. redirectURL is AREA_SERVER_URL plus the callback's path.
func NewFlow(clientID, clientSecret, authURL, tokenURL, redirectURL string, scopes []string) *Flow {
	return &Flow{
		cfg: oauth2.Config{ClientID: clientID, ClientSecret: clientSecret, RedirectURL: redirectURL, Scopes: scopes,
			Endpoint: oauth2.Endpoint{AuthURL: authURL, TokenURL: tokenURL}},
		http: newHTTPClient(),
	}
}

// newHTTPClient bounds each call to a provider to 30 seconds, and follows no redirect (3.7 Outgoing requests).
func newHTTPClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// AuthURL is the provider's page the user is sent to. nonce is for OpenID Connect providers, empty otherwise.
func (f *Flow) AuthURL(state, verifier, nonce string) string {
	opts := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier)}
	if nonce != "" {
		opts = append(opts, oauth2.SetAuthURLParam("nonce", nonce))
	}
	return f.cfg.AuthCodeURL(state, opts...)
}

// Exchange trades the callback's code for the provider's tokens. Its error names the provider's error code, never
// the code, the verifier or the client secret.
func (f *Flow) Exchange(ctx context.Context, code, verifier string) (catalog.TokenResponse, error) {
	tok, err := f.cfg.Exchange(context.WithValue(ctx, oauth2.HTTPClient, f.http), code, oauth2.VerifierOption(verifier))
	if err != nil {
		var re *oauth2.RetrieveError
		var ue *url.Error
		switch {
		case errors.As(err, &re):
			return catalog.TokenResponse{}, fmt.Errorf("oauth: the token endpoint refused the code: %s (HTTP %d)", re.ErrorCode, re.Response.StatusCode)
		case errors.As(err, &ue):
			return catalog.TokenResponse{}, fmt.Errorf("oauth: token endpoint: %w", ue.Err)
		}
		return catalog.TokenResponse{}, errors.New("oauth: the code exchange failed")
	}
	return catalog.TokenResponse{AccessToken: tok.AccessToken, Extra: tok.Extra}, nil
}

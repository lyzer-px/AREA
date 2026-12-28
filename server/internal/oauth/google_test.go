package oauth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
)

const clientID = "client-id.apps.googleusercontent.com"

// fakeGoogle is Google's token endpoint, answering an ID token with the claims of the test, signed with signer.
type fakeGoogle struct {
	t      *testing.T
	signer *rsa.PrivateKey
	claims map[string]any
	form   url.Values
}

func (f *fakeGoogle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	f.form = r.PostForm
	raw := ""
	if f.claims != nil {
		s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: f.signer}, nil)
		if err != nil {
			f.t.Fatal(err)
		}
		payload, _ := json.Marshal(f.claims)
		jws, err := s.Sign(payload)
		if err != nil {
			f.t.Fatal(err)
		}
		raw, _ = jws.CompactSerialize()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at", "token_type": "Bearer", "expires_in": 3600, "id_token": raw})
}

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func goodClaims() map[string]any {
	now := time.Now()
	return map[string]any{"iss": GoogleIssuer, "aud": clientID, "sub": "1180", "email": "jm@example.com",
		"email_verified": true, "nonce": "the-nonce", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}
}

// testGoogle returns Google sign-in against the fake, trusting key.
func testGoogle(t *testing.T, f *fakeGoogle, key *rsa.PrivateKey) *Google {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	flow := NewFlow(clientID, "secret", "https://accounts.google.com/o/oauth2/v2/auth", srv.URL, "https://api.test/auth/google/callback", []string{"openid"})
	return newGoogle(flow, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{key.Public()}}, clientID)
}

func TestIdentify(t *testing.T) {
	key := newKey(t)
	f := &fakeGoogle{t: t, signer: key, claims: goodClaims()}
	got, err := testGoogle(t, f, key).Identify(context.Background(), "the-code", "the-verifier", "the-nonce")
	if err != nil {
		t.Fatal(err)
	}
	if got != (Claims{Subject: "1180", Email: "jm@example.com", EmailVerified: true}) {
		t.Errorf("claims = %+v", got)
	}
	if f.form.Get("code") != "the-code" || f.form.Get("code_verifier") != "the-verifier" {
		t.Errorf("token request = %v, want the code and the PKCE verifier", f.form)
	}
}

// Case 3: every token check refuses.
func TestIdentifyRefuses(t *testing.T) {
	key := newKey(t)
	tests := []struct {
		name   string
		change func(map[string]any)
		signer *rsa.PrivateKey
		nonce  string
	}{
		{"another audience", func(c map[string]any) { c["aud"] = "someone-else" }, key, "the-nonce"},
		{"another nonce", func(map[string]any) {}, key, "other-nonce"},
		{"no nonce in the cookie", func(map[string]any) {}, key, ""},
		{"expired", func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() }, key, "the-nonce"},
		{"another issuer", func(c map[string]any) { c["iss"] = "https://evil.example" }, key, "the-nonce"},
		{"signed with another key", func(map[string]any) {}, newKey(t), "the-nonce"},
		{"no email", func(c map[string]any) { delete(c, "email") }, key, "the-nonce"},
		{"no ID token", nil, key, "the-nonce"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeGoogle{t: t, signer: tc.signer}
			if tc.change != nil {
				f.claims = goodClaims()
				tc.change(f.claims)
			}
			if _, err := testGoogle(t, f, key).Identify(context.Background(), "c", "v", tc.nonce); !errors.Is(err, ErrBadIDToken) {
				t.Errorf("error = %v, want ErrBadIDToken", err)
			}
		})
	}
}

func TestAuthURL(t *testing.T) {
	g := NewGoogle(clientID, "secret", "https://api.test/auth/google/callback")
	u, err := url.Parse(g.AuthURL("the-state", "the-verifier", "the-nonce"))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if u.Host != "accounts.google.com" || q.Get("state") != "the-state" || q.Get("nonce") != "the-nonce" ||
		q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("redirect_uri") != "https://api.test/auth/google/callback" ||
		q.Get("scope") != "openid email profile" || q.Get("client_id") != clientID {
		t.Errorf("auth URL = %s", u)
	}
	if strings.Contains(u.String(), "the-verifier") || strings.Contains(u.String(), "secret") {
		t.Errorf("auth URL %s shows the verifier or the secret", u)
	}
}

func TestExchangeErrorsHideTheCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"Bad Request"}`))
	}))
	defer srv.Close()
	_, err := NewFlow("id", "client-secret", "https://a.test", srv.URL, "https://api.test/cb", nil).Exchange(context.Background(), "the-code", "the-verifier")
	if err == nil || !strings.Contains(err.Error(), "invalid_grant") {
		t.Fatalf("error = %v, want invalid_grant", err)
	}
	for _, s := range []string{"the-code", "the-verifier", "client-secret"} {
		if strings.Contains(err.Error(), s) {
			t.Errorf("error %q shows %s", err, s)
		}
	}
}

package integration

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/engine"
	"github.com/lyzer-px/AREA/server/internal/handlers"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
	"github.com/lyzer-px/AREA/server/internal/triggers"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// The secrets of the fake Discord: none may show in an answer or a log (case 7).
const (
	clientSecret = "client-secret-xyz"
	goodCode     = "one-time-code-abc"
	accessToken  = "discord-access-token-def"
	hookID       = "1234567890"
	hookToken    = "webhook-token-ghi"
)

// fakeDiscord is Discord's token, user and webhook endpoints.
type fakeDiscord struct {
	mu        sync.Mutex
	challenge string   // the PKCE challenge of the last authorization URL
	deleted   []string // the webhook paths deleted
	deleteErr bool     // DELETE answers 500
	messages  []string // the texts posted through the webhook
}

func (f *fakeDiscord) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/oauth2/token":
		_ = r.ParseForm()
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if r.PostForm.Get("code") != goodCode || base64.RawURLEncoding.EncodeToString(sum[:]) != f.challenge {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"` + accessToken + `","token_type":"Bearer","expires_in":604800,` +
			`"scope":"identify webhook.incoming","webhook":{"id":"` + hookID + `","token":"` + hookToken + `"}}`))
	case r.Method == http.MethodGet && r.URL.Path == "/users/@me" && r.Header.Get("Authorization") == "Bearer "+accessToken:
		_, _ = w.Write([]byte(`{"id":"42","username":"jmk_discord"}`))
	case r.Method == http.MethodPost && r.URL.Path == "/webhooks/"+hookID+"/"+hookToken:
		var msg struct{ Content string }
		_ = json.NewDecoder(r.Body).Decode(&msg)
		f.messages = append(f.messages, msg.Content)
		_, _ = fmt.Fprintf(w, `{"id":"message-%d"}`, len(f.messages))
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/webhooks/"):
		f.deleted = append(f.deleted, r.URL.Path)
		if f.deleteErr {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// connServer is the server with the catalogue and the connections, Discord pointing at a fake.
type connServer struct {
	*server
	discord     *fakeDiscord
	connections *usecases.Connections
	workflows   *usecases.Workflows
	engine      *engine.Engine // not started: runServer starts it
	triggers    *triggers.Triggers
	registry    *catalog.Registry
	cookieKey   []byte
	logs        *bytes.Buffer
	session     string // area_session of jmk, signed in on the web
}

// newConnServer signs jmk in on the web. With configured false, Discord's variables are empty.
func newConnServer(t *testing.T, configured bool) *connServer {
	t.Helper()
	s := newServer(t)
	fake := &fakeDiscord{}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	id, secret := "client-id", clientSecret
	if !configured {
		id, secret = "", ""
	}
	reg, err := catalog.NewRegistry(timeblock.New(), discord.New(id, secret, srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	states := repositories.NewServices(s.db)
	if err := reg.SyncStates(context.Background(), states); err != nil {
		t.Fatal(err)
	}
	cipher, err := auth.NewCipher(auth.DeriveKey([]byte("0123456789abcdef0123456789abcdef"), auth.TokensKey))
	if err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	log := slog.New(slog.NewTextHandler(logs, nil))
	subs := repositories.NewSubscriptions(s.db)
	cs := &connServer{server: s, discord: fake, logs: logs, registry: reg, cookieKey: bytes.Repeat([]byte{7}, 32),
		connections: usecases.NewConnections(reg, states, subs, repositories.NewTx(s.db), repositories.NewWorkflows(s.db), cipher, "http://api.test", log)}
	// As cmd wires them (App.Wire).
	cs.engine = engine.New(reg, cs.connections, repositories.NewRuns(s.db), log)
	runnable := usecases.NewRunnable(reg, states, subs, repositories.NewUsers(s.db), repositories.NewWorkflows(s.db))
	cs.triggers = triggers.New(repositories.NewTriggers(s.db), runnable, cs.engine, log)
	cs.connections.UseTriggers(cs.triggers)
	cs.workflows = usecases.NewWorkflows(repositories.NewWorkflows(s.db), usecases.NewChecker(reg, subs), runnable,
		repositories.NewTx(s.db), repositories.NewTriggers(s.db), cs.triggers)
	s.h = handlers.NewRouter(handlers.Deps{
		Config:      &config.Config{Version: "test", PublicURL: "http://web.test"},
		Log:         log,
		SignIn:      usecases.NewSignIn(repositories.NewUsers(s.db), repositories.NewSignInLocks(s.db), repositories.NewSessions(s.db)),
		Catalog:     usecases.NewCatalog(reg, states, subs),
		Connections: cs.connections,
		CookieKey:   cs.cookieKey,
		Workflows:   cs.workflows,
		Runs:        usecases.NewRuns(repositories.NewRuns(s.db)),
	})
	s.addSignInUser(models.StateActive, true, passwordHash())
	cs.session = s.webSignIn()
	return cs
}

// send runs a request with the cookies, from the web client.
func (s *connServer) send(method, target string, cookies ...string) *httptest.ResponseRecorder {
	return s.sendJSON(method, target, "", cookies...)
}

// sendJSON is send with a JSON body.
func (s *connServer) sendJSON(method, target, body string, cookies ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", strings.Join(cookies, "; "))
	req.Header.Set("Origin", "http://web.test")
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	s.checkNoSecret(rec)
	return rec
}

// checkNoSecret checks the answer and the logs so far hold none of Discord's secrets (case 7).
func (s *connServer) checkNoSecret(rec *httptest.ResponseRecorder) {
	s.t.Helper()
	var shown strings.Builder
	shown.WriteString(rec.Body.String())
	for k, v := range rec.Header() {
		shown.WriteString(k + ": " + strings.Join(v, ", ") + "\n")
	}
	shown.WriteString(s.logs.String())
	for _, secret := range []string{clientSecret, goodCode, accessToken, hookToken} {
		if strings.Contains(shown.String(), secret) {
			s.t.Fatalf("%q shown in:\n%s", secret, shown.String())
		}
	}
}

// start opens the connect page as jmk and gives the state and the area_oauth cookie.
func (s *connServer) start() (state, cookie string) {
	s.t.Helper()
	rec := s.send(http.MethodGet, "/services/discord/connect", "area_session="+s.session)
	if rec.Code != http.StatusFound {
		s.t.Fatalf("connect: status %d, body %s", rec.Code, rec.Body)
	}
	loc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		s.t.Fatal(err)
	}
	q := loc.Query()
	if loc.Host != "discord.com" || q.Get("client_id") != "client-id" || q.Get("scope") != "identify webhook.incoming" ||
		q.Get("state") == "" || q.Get("code_challenge_method") != "S256" ||
		q.Get("redirect_uri") != "http://api.test/services/discord/callback" {
		s.t.Fatalf("Location %s", loc)
	}
	s.discord.mu.Lock()
	s.discord.challenge = q.Get("code_challenge")
	s.discord.mu.Unlock()
	for _, c := range rec.Result().Cookies() {
		if c.Name == oauth.CookieName {
			return q.Get("state"), c.Name + "=" + c.Value
		}
	}
	s.t.Fatal("no area_oauth cookie")
	return "", ""
}

// callback returns from Discord with query and cookies, and gives the web client's page it lands on.
func (s *connServer) callback(query url.Values, cookies ...string) string {
	s.t.Helper()
	rec := s.send(http.MethodGet, "/services/discord/callback?"+query.Encode(), cookies...)
	if rec.Code != http.StatusFound || !strings.Contains(rec.Header().Get("Set-Cookie"), oauth.CookieName+"=;") {
		s.t.Fatalf("callback: status %d, Set-Cookie %q", rec.Code, rec.Header().Get("Set-Cookie"))
	}
	return rec.Header().Get("Location")
}

// connect runs the whole flow as jmk.
func (s *connServer) connect() string {
	state, cookie := s.start()
	return s.callback(url.Values{"code": {goodCode}, "state": {state}}, cookie, "area_session="+s.session)
}

// signInOther signs in a second user, other, on the web, and gives its area_session.
func (s *connServer) signInOther() string {
	s.t.Helper()
	u := s.addUser("other", "other@example.com", models.StateActive, true)
	if err := repositories.NewUsers(s.db).SetPasswordHash(context.Background(), u.ID, passwordHash()); err != nil {
		s.t.Fatal(err)
	}
	rec := s.post("/sessions", signInBody("other", password, "web"))
	for _, c := range rec.Result().Cookies() {
		if c.Name == "area_session" {
			return c.Value
		}
	}
	s.t.Fatalf("no cookie: status %d", rec.Code)
	return ""
}

// discordView is Discord in GET /services.
func (s *connServer) discordView() map[string]any {
	s.t.Helper()
	rec := s.send(http.MethodGet, "/services", "area_session="+s.session)
	var body struct{ Services []map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		s.t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	for _, sv := range body.Services {
		if sv["id"] == "discord" {
			return sv
		}
	}
	s.t.Fatalf("no Discord in %s", rec.Body)
	return nil
}

func TestConnectService(t *testing.T) {
	const connected = "http://web.test/services?connected=discord"

	// Cases 1 and 2: connected, the webhook stored sealed, and given back for a call.
	t.Run("1 and 2. connect", func(t *testing.T) {
		s := newConnServer(t, true)
		if got := s.connect(); got != connected {
			t.Fatalf("landed on %s", got)
		}
		var sub models.Subscription
		if err := s.db.First(&sub).Error; err != nil {
			t.Fatal(err)
		}
		if sub.Status != models.SubscriptionActive || sub.ExternalAccountID != "42" || sub.ExternalAccountName != "jmk_discord" ||
			sub.Scopes != "identify webhook.incoming" || sub.RefreshToken != nil || sub.TokenExpiresAt != nil {
			t.Errorf("subscription = %+v", sub)
		}
		if bytes.Contains(sub.AccessToken, []byte(hookID)) || bytes.Contains(sub.AccessToken, []byte(hookToken)) {
			t.Error("the webhook is stored in plain text")
		}
		if v := s.discordView(); v["connection"] != "active" || v["account_name"] != "jmk_discord" {
			t.Errorf("catalogue = %v", v)
		}
		token, err := s.connections.Token(context.Background(), sub.UserID, "discord")
		if err != nil || token != hookID+"/"+hookToken {
			t.Errorf("Token = %q, %v", token, err)
		}
	})

	// Case 3: the callback refused before any call to Discord.
	t.Run("3. callback refusals", func(t *testing.T) {
		s := newConnServer(t, true)
		state, cookie := s.start()
		session := "area_session=" + s.session
		good := url.Values{"code": {goodCode}, "state": {state}}
		var st oauth.FlowState
		st.State, st.Flow, st.Service, st.Verifier = state, oauth.FlowConnect, "discord", "v"
		other, _ := oauth.Seal(bytes.Repeat([]byte{8}, 32), st, time.Now())
		expired, _ := oauth.Seal(s.cookieKey, st, time.Now().Add(-11*time.Minute))
		otherSession := "area_session=" + s.signInOther()
		for name, tc := range map[string]struct {
			query   url.Values
			cookies []string
			want    string
		}{
			"no cookie":     {good, []string{session}, "connect_failed"},
			"another key":   {good, []string{other.Name + "=" + other.Value, session}, "connect_failed"},
			"expired":       {good, []string{expired.Name + "=" + expired.Value, session}, "connect_failed"},
			"another state": {url.Values{"code": {goodCode}, "state": {"forged"}}, []string{cookie, session}, "connect_failed"},
			"another user":  {good, []string{cookie, otherSession}, "connect_failed"},
			"no session":    {good, []string{cookie}, "not_signed_in"},
			"no code":       {url.Values{"state": {state}}, []string{cookie, session}, "connect_failed"},
			"code refused":  {url.Values{"code": {"used-code"}, "state": {state}}, []string{cookie, session}, "connect_failed"},
		} {
			if got := s.callback(tc.query, tc.cookies...); got != "http://web.test/services?error="+tc.want {
				t.Errorf("%s: landed on %s", name, got)
			}
		}
		if s.count(&models.Subscription{}) != 0 {
			t.Error("a subscription is stored")
		}
	})

	// Case 4: the user refused on Discord's page.
	t.Run("4. consent refused", func(t *testing.T) {
		s := newConnServer(t, true)
		state, cookie := s.start()
		got := s.callback(url.Values{"error": {"access_denied"}, "state": {state}}, cookie, "area_session="+s.session)
		if got != "http://web.test/services?error=connect_cancelled" || s.count(&models.Subscription{}) != 0 {
			t.Errorf("landed on %s, %d subscriptions", got, s.count(&models.Subscription{}))
		}
	})

	// Case 5: the connect page refused.
	t.Run("5. already connected", func(t *testing.T) {
		s := newConnServer(t, true)
		s.connect()
		rec := s.send(http.MethodGet, "/services/discord/connect", "area_session="+s.session)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status %d", rec.Code)
		}
		s.checkCode(rec, "service_already_connected")
	})
	t.Run("5. disabled by an admin", func(t *testing.T) {
		s := newConnServer(t, true)
		if err := s.db.Model(&models.ServiceState{}).Where("id = ?", "discord").
			Updates(map[string]any{"enabled": false, "disabled_reason": "maintenance"}).Error; err != nil {
			t.Fatal(err)
		}
		rec := s.send(http.MethodGet, "/services/discord/connect", "area_session="+s.session)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status %d", rec.Code)
		}
		s.checkCode(rec, "service_disabled")
	})
	t.Run("5. variables empty", func(t *testing.T) {
		s := newConnServer(t, false)
		rec := s.send(http.MethodGet, "/services/discord/connect", "area_session="+s.session)
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status %d", rec.Code)
		}
		s.checkCode(rec, "service_not_configured")
		if v := s.discordView(); v["enabled"] != false || v["connection"] != "none" {
			t.Errorf("catalogue = %v", v)
		}
	})
}

// Case 6: disconnecting deletes the webhook, then the subscription, even when Discord refuses.
func TestDisconnectService(t *testing.T) {
	for _, deleteErr := range []bool{false, true} {
		s := newConnServer(t, true)
		s.connect()
		s.discord.deleteErr = deleteErr
		rec := s.send(http.MethodDelete, "/services/discord/connection", "area_session="+s.session)
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["service"] != "discord" || body["disconnected"] != true || fmt.Sprint(body["disabled_workflows"]) != "[]" ||
			body["revoke_failed"] != deleteErr {
			t.Errorf("Discord refusing %v: body %v", deleteErr, body)
		}
		if len(s.discord.deleted) != 1 || s.discord.deleted[0] != "/webhooks/"+hookID+"/"+hookToken {
			t.Errorf("deleted %v", s.discord.deleted)
		}
		if s.count(&models.Subscription{}) != 0 || s.discordView()["connection"] != "none" {
			t.Error("still connected")
		}
		if again := s.send(http.MethodDelete, "/services/discord/connection", "area_session="+s.session); again.Code != http.StatusNotFound {
			t.Errorf("twice: status %d", again.Code)
		}
	}
}

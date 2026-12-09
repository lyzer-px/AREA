package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// signOut sends DELETE /sessions/current with headers.
func (s *server) signOut(headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodDelete, "/sessions/current", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	return rec
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

// webSignIn signs in as the web client and gives the area_session cookie it got.
func (s *server) webSignIn() string {
	s.t.Helper()
	rec := s.post("/sessions", signInBody("jmk", password, "web"))
	for _, c := range rec.Result().Cookies() {
		if c.Name == "area_session" {
			return c.Value
		}
	}
	s.t.Fatalf("no cookie: status %d, body %s", rec.Code, rec.Body)
	return ""
}

func TestSignOut(t *testing.T) {
	t.Run("2. no token: 401", func(t *testing.T) {
		s := newServer(t)
		rec := s.signOut(nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d", rec.Code)
		}
		s.checkCode(rec, "not_signed_in")
	})

	t.Run("11. bearer: 204, then the token is refused; the other device stays signed in", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		_, phone := s.signIn("jmk", password)
		_, tablet := s.signIn("jmk", password)
		if rec := s.signOut(bearer(phone)); rec.Code != http.StatusNoContent {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		if rec := s.signOut(bearer(phone)); rec.Code != http.StatusUnauthorized {
			t.Errorf("the ended token: status %d", rec.Code)
		}
		if rec := s.signOut(bearer(tablet)); rec.Code != http.StatusNoContent {
			t.Errorf("the other session: status %d", rec.Code)
		}
	})

	t.Run("5 and 12. cookie: refused from another site, then 204 from the web client with the cookie expired", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		cookie := "area_session=" + s.webSignIn()
		for _, origin := range []string{"", "https://evil.example"} {
			rec := s.signOut(map[string]string{"Cookie": cookie, "Origin": origin})
			if rec.Code != http.StatusForbidden {
				t.Fatalf("Origin %q: status %d", origin, rec.Code)
			}
			s.checkCode(rec, "cross_site_request")
		}
		rec := s.signOut(map[string]string{"Cookie": cookie, "Origin": "http://web.test"})
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status %d, body %s", rec.Code, rec.Body)
		}
		if set := rec.Header().Get("Set-Cookie"); !strings.HasPrefix(set, "area_session=;") || !strings.Contains(set, "Max-Age=0") {
			t.Errorf("Set-Cookie %q, want area_session expired", set)
		}
		if s.count(&models.Session{}) != 0 {
			t.Error("the session is still stored")
		}
	})

	t.Run("8. a session past its 7 days: 401", func(t *testing.T) {
		s := newServer(t)
		s.addSignInUser(models.StateActive, true, passwordHash())
		_, token := s.signIn("jmk", password)
		if err := s.db.Exec("UPDATE sessions SET created_at = created_at - interval '7 days', expires_at = expires_at - interval '7 days'").Error; err != nil {
			t.Fatal(err)
		}
		if rec := s.signOut(bearer(token)); rec.Code != http.StatusUnauthorized {
			t.Fatalf("status %d", rec.Code)
		}
	})

	for _, state := range []string{models.StateDisabled, models.StateBanned} {
		t.Run("9. the account "+state+" since sign-in: 401", func(t *testing.T) {
			s := newServer(t)
			u := s.addSignInUser(models.StateActive, true, passwordHash())
			_, token := s.signIn("jmk", password)
			if err := s.db.Model(u).Update("state", state).Error; err != nil {
				t.Fatal(err)
			}
			if rec := s.signOut(bearer(token)); rec.Code != http.StatusUnauthorized {
				t.Fatalf("status %d", rec.Code)
			}
		})
	}
}

// DeleteAllFor ends every session of one account, and only of it (RG11).
func TestDeleteAllSessions(t *testing.T) {
	s := newServer(t)
	u := s.addSignInUser(models.StateActive, true, passwordHash())
	s.signIn("jmk", password)
	s.signIn("jmk", password)
	other := s.addUser("ada", "ada@example.com", models.StateActive, true)
	if _, err := repositories.NewSessions(s.db).Create(context.Background(), other.ID, []byte("ada's token hash"), u.CreatedAt); err != nil {
		t.Fatal(err)
	}
	n, err := repositories.NewSessions(s.db).DeleteAllFor(context.Background(), u.ID)
	if err != nil || n != 2 || s.count(&models.Session{}) != 1 {
		t.Fatalf("deleted %d, err %v, left %d", n, err, s.count(&models.Session{}))
	}
}

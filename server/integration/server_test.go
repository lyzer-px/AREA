// Package integration runs the server's routes against a real PostgreSQL (docs/development/testing.md).
// Each test gets its own database, with every migration applied, dropped when the test ends.
// Run: start the Compose db, export the values of .env.example, then go test ./integration/
package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/pressly/goose/v3"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/database"
	"github.com/lyzer-px/AREA/server/internal/handlers"
	"github.com/lyzer-px/AREA/server/internal/mail"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/usecases"
	"github.com/lyzer-px/AREA/server/migrations"
)

// pgURL is the URL of the database name, on the server of the POSTGRES_* variables.
func pgURL(name string) string {
	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort(os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_PORT")),
		Path:   "/" + name,
	}).String()
}

// emptyDB creates a database with no table, dropped when the test ends, and returns its URL.
func emptyDB(t *testing.T) string {
	t.Helper()
	if os.Getenv("POSTGRES_HOST") == "" {
		t.Skip("POSTGRES_HOST is not set: start the Compose db, then export the values of .env.example")
	}
	admin, err := sql.Open("pgx", pgURL(os.Getenv("POSTGRES_DB")))
	if err != nil {
		t.Fatal(err)
	}
	name := "area_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec("CREATE DATABASE " + name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE " + name + " WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		_ = admin.Close()
	})
	return pgURL(name)
}

// migrateUp applies every migration, as the migrate command does.
func migrateUp(t *testing.T, conn *sql.DB) {
	t.Helper()
	goose.SetBaseFS(migrations.FS)
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(conn, "."); err != nil {
		t.Fatal(err)
	}
}

// newDB creates an empty database, applies the migrations, and drops it when the test ends.
func newDB(t *testing.T) *database.DB {
	t.Helper()
	url := emptyDB(t)
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	migrateUp(t, conn)
	_ = conn.Close()

	db, err := database.Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close(db) }) // runs before the DROP
	return db
}

// server is the real router on a fresh database, with the use cases wired as cmd does, and a fake mailer.
type server struct {
	t    *testing.T
	db   *database.DB
	mail *mail.Fake
	h    http.Handler
}

func newServer(t *testing.T) *server {
	t.Helper()
	db := newDB(t)
	fake := &mail.Fake{}
	log := slog.New(slog.DiscardHandler)
	accounts := usecases.NewAccounts(repositories.NewTx(db), repositories.NewUsers(db), repositories.NewAccountTokens(db),
		repositories.NewSessions(db), repositories.NewSignInLocks(db), fake, log, "http://web.test")
	h := handlers.NewRouter(handlers.Deps{
		Config:   &config.Config{Version: "test", PublicURL: "http://web.test"},
		Log:      log,
		Ping:     func(ctx context.Context) error { return db.WithContext(ctx).Exec("SELECT 1").Error },
		Accounts: accounts,
		SignIn:   usecases.NewSignIn(repositories.NewUsers(db), repositories.NewSignInLocks(db), repositories.NewSessions(db)),
	})
	return &server{t: t, db: db, mail: fake, h: h}
}

func (s *server) post(path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	return rec
}

// checkCode checks the problem body carries code.
func (s *server) checkCode(rec *httptest.ResponseRecorder, code string) {
	s.t.Helper()
	var p struct{ Code string }
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || p.Code != code {
		s.t.Fatalf("body %s, want code %s", rec.Body, code)
	}
}

// count is the number of rows of model's table.
func (s *server) count(model any) int64 {
	s.t.Helper()
	var n int64
	if err := s.db.Model(model).Count(&n).Error; err != nil {
		s.t.Fatal(err)
	}
	return n
}

// templates lists the template of each email sent so far.
func (s *server) templates() []string {
	var names []string
	for _, m := range s.mail.Messages() {
		names = append(names, m.Template)
	}
	return names
}

// emailedToken is the token of the confirmation link in the last email, read from its text as a user would.
func (s *server) emailedToken() string { return s.linkToken("/confirm") }

// linkToken is the token of the link to the web client's path in the last email, read from its text.
func (s *server) linkToken(path string) string {
	s.t.Helper()
	msgs := s.mail.Messages()
	if len(msgs) == 0 {
		s.t.Fatal("no email sent")
	}
	m := msgs[len(msgs)-1]
	_, body, err := mail.Render(m.Template, m.Lang, m.Data)
	if err != nil {
		s.t.Fatal(err)
	}
	match := regexp.MustCompile(regexp.QuoteMeta("http://web.test"+path) + `\?token=([A-Za-z0-9_-]{43})`).FindStringSubmatch(body)
	if match == nil {
		s.t.Fatalf("no %s link in %q", path, body)
	}
	return match[1]
}

package cmd

import (
	"context"
	"log/slog"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/database"
	"github.com/lyzer-px/AREA/server/internal/handlers"
	"github.com/lyzer-px/AREA/server/internal/mail"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// App holds what the server shares, built once by a command that needs the database.
// It lives in cmd so no layer can import it (3.2, L3): each layer gets only its part, handlers get Deps.
type App struct {
	Config   *config.Config
	Log      *slog.Logger
	DB       *database.DB
	Registry *catalog.Registry
}

// newApp builds the catalogue and opens the database with the loaded configuration. Close it when the
// command ends.
func newApp() (*App, error) {
	registry, err := newRegistry(cfg)
	if err != nil {
		return nil, err
	}
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	return &App{Config: cfg, Log: slog.Default(), DB: db, Registry: registry}, nil
}

// Close closes the database.
func (a *App) Close() error { return database.Close(a.DB) }

// Deps is the handlers' part: the use cases, never the database itself (3.2, L4), and a ping for /health.
func (a *App) Deps() handlers.Deps {
	return handlers.Deps{
		Config: a.Config,
		Log:    a.Log,
		Ping:   func(ctx context.Context) error { return a.DB.WithContext(ctx).Exec("SELECT 1").Error },
		Accounts: usecases.NewAccounts(repositories.NewTx(a.DB), repositories.NewUsers(a.DB), repositories.NewAccountTokens(a.DB),
			repositories.NewSessions(a.DB), repositories.NewSignInLocks(a.DB), mail.NewSMTP(a.Config), a.Log, a.Config.PublicURL),
		SignIn:    usecases.NewSignIn(repositories.NewUsers(a.DB), repositories.NewSignInLocks(a.DB), repositories.NewSessions(a.DB)),
		Catalog:   usecases.NewCatalog(a.Registry, repositories.NewServices(a.DB)),
		Google:    a.googleSignIn(),
		CookieKey: auth.DeriveKey(a.Config.EncryptionKey, auth.CookiesKey),
	}
}

// googleSignIn is nil while GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET are empty: /auth/google then answers 503.
func (a *App) googleSignIn() handlers.GoogleSignIn {
	if a.Config.GoogleClientID == "" {
		return nil
	}
	google := oauth.NewGoogle(a.Config.GoogleClientID, a.Config.GoogleClientSecret, a.Config.ServerURL+"/auth/google/callback")
	return usecases.NewGoogleSignIn(repositories.NewTx(a.DB), repositories.NewUsers(a.DB), repositories.NewGoogleIdentities(a.DB),
		repositories.NewSessions(a.DB), google, mail.NewSMTP(a.Config), a.Log, a.Config.PublicURL)
}

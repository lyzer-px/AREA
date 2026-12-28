package cmd

import (
	"context"
	"errors"
	"log/slog"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/database"
	"github.com/lyzer-px/AREA/server/internal/engine"
	"github.com/lyzer-px/AREA/server/internal/handlers"
	"github.com/lyzer-px/AREA/server/internal/mail"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/triggers"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// App holds what the server shares, built once by a command that needs the database.
// It lives in cmd so no layer can import it (3.2, L3): each layer gets only its part, handlers get Deps.
type App struct {
	Config   *config.Config
	Log      *slog.Logger
	DB       *database.DB
	Registry *catalog.Registry
	Cipher   *auth.Cipher // the service tokens at rest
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
	cipher, err := auth.NewCipher(auth.DeriveKey(cfg.EncryptionKey, auth.TokensKey))
	if err != nil {
		return nil, errors.Join(err, database.Close(db))
	}
	return &App{Config: cfg, Log: slog.Default(), DB: db, Registry: registry, Cipher: cipher}, nil
}

// Close closes the database.
func (a *App) Close() error { return database.Close(a.DB) }

// Runtime is what serve runs: the handlers' part, the engine, and the triggers the scheduler fires.
type Runtime struct {
	Deps     handlers.Deps
	Engine   *engine.Engine
	Triggers *triggers.Triggers
}

// Wire builds the use cases once. Connections and Triggers call each other (3.3): Triggers reads tokens through
// the engine, Connections disarms through Triggers, so Connections gets Triggers once both exist.
func (a *App) Wire() Runtime {
	subs, workflows, tx := repositories.NewSubscriptions(a.DB), repositories.NewWorkflows(a.DB), repositories.NewTx(a.DB)
	states, triggerStates := repositories.NewServices(a.DB), repositories.NewTriggers(a.DB)
	connections := usecases.NewConnections(a.Registry, states, subs, tx, workflows, a.Cipher, a.Config.ServerURL, a.Log)
	eng := engine.New(a.Registry, connections, repositories.NewRuns(a.DB), a.Log)
	runnable := usecases.NewRunnable(a.Registry, states, subs, repositories.NewUsers(a.DB), workflows)
	trg := triggers.New(triggerStates, runnable, eng, a.Log)
	connections.UseTriggers(trg)
	return Runtime{Engine: eng, Triggers: trg, Deps: handlers.Deps{
		Config: a.Config,
		Log:    a.Log,
		Ping:   func(ctx context.Context) error { return a.DB.WithContext(ctx).Exec("SELECT 1").Error },
		Accounts: usecases.NewAccounts(tx, repositories.NewUsers(a.DB), repositories.NewAccountTokens(a.DB),
			repositories.NewSessions(a.DB), repositories.NewSignInLocks(a.DB), mail.NewSMTP(a.Config), a.Log, a.Config.PublicURL),
		SignIn:      usecases.NewSignIn(repositories.NewUsers(a.DB), repositories.NewSignInLocks(a.DB), repositories.NewSessions(a.DB)),
		Catalog:     usecases.NewCatalog(a.Registry, states, subs),
		Google:      a.googleSignIn(),
		CookieKey:   auth.DeriveKey(a.Config.EncryptionKey, auth.CookiesKey),
		Connections: connections,
		Workflows:   usecases.NewWorkflows(workflows, usecases.NewChecker(a.Registry, subs), runnable, tx, triggerStates, trg),
		Runs:        usecases.NewRuns(repositories.NewRuns(a.DB)),
	}}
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

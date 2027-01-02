package cmd

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/catalog"
	"github.com/lyzer-px/AREA/server/internal/engine"
	"github.com/lyzer-px/AREA/server/internal/handlers"
	"github.com/lyzer-px/AREA/server/internal/repositories"
	"github.com/lyzer-px/AREA/server/internal/scheduler"
	"github.com/lyzer-px/AREA/server/internal/services/discord"
	"github.com/lyzer-px/AREA/server/internal/services/github"
	"github.com/lyzer-px/AREA/server/internal/services/timeblock"
	"github.com/lyzer-px/AREA/server/internal/triggers"
	"github.com/lyzer-px/AREA/server/migrations"
)

// shutdownTimeout bounds how long the requests in progress may take once SIGTERM arrives.
const shutdownTimeout = 10 * time.Second

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server on :8080, until SIGINT or SIGTERM",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		// The order is 3.8's boot sequence. The first line gives the version, never a variable's value.
		slog.Info("starting", "version", cfg.Version)
		app, err := newApp()
		if err != nil {
			return err
		}
		sqlDB, err := app.DB.DB()
		if err == nil {
			err = migrations.Check(cmd.Context(), sqlDB)
		}
		if err == nil {
			err = app.Registry.SyncStates(cmd.Context(), repositories.NewServices(app.DB))
		}
		rt := app.Wire()
		if err == nil {
			// The engine's context is not the signal's: on SIGTERM, Stop lets the runs finish first.
			err = rt.Engine.Start(cmd.Context(), engine.Workers)
		}
		if err == nil {
			jobs := scheduler.New(cmd.Context(), app.Log)
			jobs.Every("clock", triggers.ClockTick, rt.Triggers.FireClocks)
			err = serve(cmd.Context(), handlers.NewRouter(rt.Deps))
			jobs.Stop() // 3.5, Stopping the server: HTTP, then the scheduler, then the engine
			rt.Engine.Stop()
		}
		if err = errors.Join(err, app.Close()); err == nil {
			slog.Info("stopped")
		}
		return err
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

// newRegistry lists the services, in the order the catalogue shows them. Add a service here, and nowhere else (docs/services).
func newRegistry(c *config.Config) (*catalog.Registry, error) {
	return catalog.NewRegistry(
		timeblock.New(),
		discord.New(c.DiscordClientID, c.DiscordClientSecret, discord.BaseURL),
		github.New(cfg.GitHubClientID, cfg.GitHubClientSecret, github.BaseURL),
	)
}

// serve answers on :8080 until a signal, then lets the requests in progress finish. The caller then stops
// the engine (3.5, Stopping the server).
func serve(ctx context.Context, h http.Handler) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	ln, err := net.Listen("tcp", ":8080") //nolint:gosec // G102: in a container the server must answer on every interface
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	slog.Info("listening", "addr", ln.Addr().String())

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	slog.Info("stopping")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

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

	"github.com/lyzer-px/AREA/server/internal/database"
	"github.com/lyzer-px/AREA/server/internal/handlers"
)

// shutdownTimeout bounds how long the requests in progress may take once SIGTERM arrives.
const shutdownTimeout = 10 * time.Second

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server on :8080, until SIGINT or SIGTERM",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		db, err := database.Open(cfg.DatabaseURL)
		if err != nil {
			return err
		}
		ping := func(ctx context.Context) error { return db.WithContext(ctx).Exec("SELECT 1").Error }
		err = serve(cmd.Context(), handlers.NewRouter(handlers.Deps{Config: cfg, Log: slog.Default(), Ping: ping}))
		if err = errors.Join(err, database.Close(db)); err == nil {
			slog.Info("stopped")
		}
		return err
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}

// serve answers on :8080 until a signal, then lets the requests in progress finish.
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
	slog.Info("starting", "version", cfg.Version, "addr", ln.Addr().String(), "config", cfg)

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

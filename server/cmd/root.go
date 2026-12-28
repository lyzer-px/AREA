// Package cmd holds the Cobra commands that start and maintain the server.
package cmd

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/logger"
)

// cfg is loaded once, before any subcommand runs.
var cfg *config.Config

var rootCmd = &cobra.Command{
	Use:          "area",
	Short:        "AREA server",
	SilenceUsage: true,
	PersistentPreRunE: func(*cobra.Command, []string) (err error) {
		if cfg, err = config.Load(); err != nil {
			return err
		}
		slog.SetDefault(logger.New(os.Stdout, cfg.LogLevel))
		return nil
	},
}

// Execute runs the command named on the command line, and exits 1 when it fails.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

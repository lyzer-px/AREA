package cmd

import (
	"log/slog"

	"github.com/spf13/cobra"

	"github.com/lyzer-px/AREA/server/internal/database"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Add the built-in data: templates, and a first admin in development",
	Args:  cobra.NoArgs,
	RunE: func(*cobra.Command, []string) error {
		db, err := database.Open(cfg.DatabaseURL)
		if err != nil {
			return err
		}
		slog.Info("seed: nothing to do") // the templates and the first admin come with later stories
		return database.Close(db)
	},
}

func init() {
	rootCmd.AddCommand(seedCmd)
}

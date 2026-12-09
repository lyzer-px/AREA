package cmd

import (
	"log/slog"
	"net/http"
	"net/http/httptest"

	"github.com/spf13/cobra"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/handlers"
)

var openapiCmd = &cobra.Command{
	Use:   "openapi",
	Short: "Print the OpenAPI description in YAML, with no database and no configuration",
	Args:  cobra.NoArgs,
	// Replaces the root's config.Load: the description needs no environment variable.
	PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
	RunE: func(cmd *cobra.Command, _ []string) error {
		// The version is fixed so the committed server/openapi.yaml does not change from one build to the next.
		h := handlers.NewRouter(handlers.Deps{Config: &config.Config{Version: "dev"}, Log: slog.New(slog.DiscardHandler)})
		// The bytes the server serves at /openapi.yaml, so the file and the live description are the same.
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil))
		_, err := cmd.OutOrStdout().Write(rec.Body.Bytes())
		return err
	},
}

func init() {
	rootCmd.AddCommand(openapiCmd)
}

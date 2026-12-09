package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/lyzer-px/AREA/server/internal/handlers"
)

var openapiFormat string

var openapiCmd = &cobra.Command{
	Use:   "openapi",
	Short: "Print the OpenAPI description, in YAML or JSON, with no database and no configuration",
	Args:  cobra.NoArgs,
	// Replaces the root's config.Load: the description needs no environment variable.
	PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
	RunE: func(cmd *cobra.Command, _ []string) error {
		gin.SetMode(gin.ReleaseMode) // no route listing: stdout is the description
		// The version is fixed so the committed server/openapi.yaml does not change from one build to the next.
		api := handlers.NewAPI(gin.New(), "dev")
		handlers.RegisterAll(api, handlers.Deps{})

		var out []byte
		var err error
		switch openapiFormat {
		case "yaml":
			out, err = api.OpenAPI().YAML() // what /openapi.yaml serves
		case "json":
			out, err = json.MarshalIndent(api.OpenAPI(), "", "  ")
			out = append(out, '\n')
		default:
			return fmt.Errorf("--format must be yaml or json, not %q", openapiFormat)
		}
		if err != nil {
			return err
		}
		_, err = cmd.OutOrStdout().Write(out)
		return err
	},
}

func init() {
	openapiCmd.Flags().StringVar(&openapiFormat, "format", "yaml", "yaml or json")
	rootCmd.AddCommand(openapiCmd)
}

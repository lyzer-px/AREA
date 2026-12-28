package cmd

import (
	"github.com/spf13/cobra"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Add the built-in data: templates, and a first admin in development",
	Args:  cobra.NoArgs,
	RunE: func(*cobra.Command, []string) error {
		app, err := newApp()
		if err != nil {
			return err
		}
		app.Log.Info("seed: nothing to do") // the templates and the first admin come with later stories
		return app.Close()
	},
}

func init() {
	rootCmd.AddCommand(seedCmd)
}

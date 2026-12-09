package cmd

import (
	"database/sql"
	"errors"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/pressly/goose/v3"
	"github.com/spf13/cobra"

	"github.com/lyzer-px/AREA/server/migrations"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Apply or roll back the database migrations",
}

func init() {
	rootCmd.AddCommand(migrateCmd)
	migrateCmd.AddCommand(
		migration("up", "Apply every pending migration", goose.Up),
		migration("down", "Roll back the last migration", goose.Down),
		migration("status", "Show which migrations are applied", goose.Status),
	)
}

// migration builds a subcommand that runs one Goose operation on the embedded migrations.
func migration(use, short string, run func(*sql.DB, string, ...goose.OptionsFunc) error) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) (err error) {
			db, err := sql.Open("pgx", cfg.DatabaseURL)
			if err != nil {
				return err
			}
			defer func() { err = errors.Join(err, db.Close()) }()

			goose.SetBaseFS(migrations.FS)
			if err := goose.SetDialect("postgres"); err != nil {
				return err
			}
			return run(db, ".")
		},
	}
}

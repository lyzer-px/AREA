package migrations

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"
)

// Check refuses a database whose schema is not at the newest embedded migration (3.8, Boot sequence).
// It creates Goose's version table when it is missing, as migrate up would.
func Check(ctx context.Context, db *sql.DB) error {
	p, err := goose.NewProvider(goose.DialectPostgres, db, FS)
	if err != nil {
		return err
	}
	current, err := p.GetDBVersion(ctx)
	if err != nil {
		return err
	}
	sources := p.ListSources()
	latest := sources[len(sources)-1].Version
	switch {
	case current < latest:
		return fmt.Errorf("the database schema is at version %d, this image needs %d: run migrate up", current, latest)
	case current > latest:
		return fmt.Errorf("the database is ahead of this image: schema version %d, this image knows up to %d", current, latest)
	}
	return nil
}

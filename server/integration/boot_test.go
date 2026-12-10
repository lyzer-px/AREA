package integration

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/lyzer-px/AREA/server/migrations"
)

// TestSchemaCheck: serve starts only on a schema at the newest embedded migration (3.8, Boot sequence).
func TestSchemaCheck(t *testing.T) {
	conn, err := sql.Open("pgx", emptyDB(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := context.Background()

	if err := migrations.Check(ctx, conn); err == nil || !strings.Contains(err.Error(), "run migrate up") {
		t.Errorf("empty database: Check() = %v, want run migrate up", err)
	}
	migrateUp(t, conn)
	if err := migrations.Check(ctx, conn); err != nil {
		t.Errorf("migrated database: Check() = %v, want nil", err)
	}
	if _, err := conn.Exec("INSERT INTO goose_db_version (version_id, is_applied) VALUES (99991231235959, true)"); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Check(ctx, conn); err == nil || !strings.Contains(err.Error(), "ahead of this image") {
		t.Errorf("newer database: Check() = %v, want ahead of this image", err)
	}
}

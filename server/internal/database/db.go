// Package database opens the GORM connection to PostgreSQL.
package database

import (
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is GORM's handle, named here so the packages that may not import GORM (3.2, L2) can hold one.
type DB = gorm.DB

// connectFor is how long Open waits for a database that is still starting (3.8, Boot sequence).
const connectFor = 30 * time.Second

// Open connects to PostgreSQL and checks the connection, retrying every second for connectFor.
func Open(url string) (*gorm.DB, error) {
	deadline := time.Now().Add(connectFor)
	for {
		// GORM's own logger prints queries with their values: the server logs through slog instead.
		// TranslateError turns a unique violation into gorm.ErrDuplicatedKey, for the repositories' ErrDuplicate.
		db, err := gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Discard, TranslateError: true})
		if err == nil || time.Now().After(deadline) {
			return db, err
		}
		if db != nil {
			_ = Close(db) // the ping failed: drop this pool before the next try
		}
		time.Sleep(time.Second)
	}
}

// Close closes the connection pool.
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

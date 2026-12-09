// Package database opens the GORM connection to PostgreSQL.
package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is GORM's handle, named here so the packages that may not import GORM (3.2, L2) can hold one.
type DB = gorm.DB

// Open connects to PostgreSQL and checks the connection.
func Open(url string) (*gorm.DB, error) {
	// GORM's own logger prints queries with their values: the server logs through slog instead.
	// TranslateError turns a unique violation into gorm.ErrDuplicatedKey, for the repositories' ErrDuplicate.
	return gorm.Open(postgres.Open(url), &gorm.Config{Logger: logger.Discard, TranslateError: true})
}

// Close closes the connection pool.
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

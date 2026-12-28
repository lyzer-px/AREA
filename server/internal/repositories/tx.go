// Package repositories runs the queries, with GORM: one file per table group (3.1, 3.2).
package repositories

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// The errors the use cases interpret (3.2 Errors). Any other error is returned as the database gave it.
var (
	ErrNotFound  = errors.New("repositories: not found")
	ErrDuplicate = errors.New("repositories: duplicate value of a unique column")
)

type txKey struct{}

// Tx opens the transactions of the use cases (3.2 Transactions).
type Tx struct{ db *gorm.DB }

// NewTx returns the transaction opener of db.
func NewTx(db *gorm.DB) *Tx { return &Tx{db: db} }

// InTx runs fn in one transaction, carried in its context: committed when fn returns nil, rolled back otherwise.
// Called inside a transaction, fn joins it.
func (t *Tx) InTx(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return fn(ctx)
	}
	return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

// conn returns the transaction carried by ctx, or db outside one.
func conn(ctx context.Context, db *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return db.WithContext(ctx)
}

// translate turns GORM's "no row" and "unique violation" into ErrNotFound and ErrDuplicate.
func translate(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrDuplicate
	}
	return err
}

package store

import (
	"context"
	"database/sql"
	_ "embed"

	"github.com/pkg/errors"
)

//go:embed fork/sqlite.sql
var forkSQLiteSchema string

// migrateFork creates the tables this fork adds. They exist for SQLite only.
func (s *Store) migrateFork(ctx context.Context) error {
	if s.profile.Driver != "sqlite" {
		return nil
	}
	if err := s.executeInTransaction(ctx, func(tx *sql.Tx) error {
		return s.execute(ctx, tx, forkSQLiteSchema)
	}); err != nil {
		return errors.Wrap(err, "failed to apply fork schema")
	}
	return nil
}

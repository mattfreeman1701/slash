package sqlite

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
)

// querier is satisfied by both *sql.DB and *sql.Tx.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func insertShortcutAliases(ctx context.Context, tx *sql.Tx, shortcutID int32, aliases []string) error {
	for _, alias := range aliases {
		if _, err := tx.ExecContext(ctx, `INSERT INTO shortcut_alias (name, shortcut_id) VALUES (?, ?)`, alias, shortcutID); err != nil {
			return errors.Wrapf(err, "failed to add alias %q", alias)
		}
	}
	return nil
}

// listShortcutAliases returns aliases by shortcut id, in the order they were saved.
// A nil shortcutID returns those of every shortcut.
func listShortcutAliases(ctx context.Context, q querier, shortcutID *int32) (map[int32][]string, error) {
	query, args := `SELECT shortcut_id, name FROM shortcut_alias`, []any{}
	if shortcutID != nil {
		query, args = query+` WHERE shortcut_id = ?`, append(args, *shortcutID)
	}
	rows, err := q.QueryContext(ctx, query+` ORDER BY rowid`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	aliases := map[int32][]string{}
	for rows.Next() {
		var id int32
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		aliases[id] = append(aliases[id], name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return aliases, nil
}

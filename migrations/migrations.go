package migrations

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
)

//go:embed 001_init.up.sql
var upSQL string

//go:embed 001_init.down.sql
var downSQL string

func Apply(ctx context.Context, db *sql.DB, direction string) error {
	if direction != "up" && direction != "down" {
		return fmt.Errorf("unknown migration direction: %s", direction)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(840391)`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY)`); err != nil {
		return err
	}
	var applied bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=1)`).Scan(&applied); err != nil {
		return err
	}
	if direction == "up" && !applied {
		if _, err = tx.ExecContext(ctx, upSQL); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES(1)`); err != nil {
			return err
		}
	}
	if direction == "down" && applied {
		if _, err = tx.ExecContext(ctx, downSQL); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version=1`); err != nil {
			return err
		}
	}
	return tx.Commit()
}

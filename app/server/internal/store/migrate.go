package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Migration files are named NNNN_what.sql, numbered from 0001 with no gaps; file N brings the schema from version N-1
// to N. A file, once merged, is never changed: a change to the schema is a new file.
//
//go:embed migrations/*.sql
var migrationFiles embed.FS

// migrations returns the SQL of each embedded migration in order, element i bringing the schema to version i+1.
func migrations() []string {
	return migrationsIn(migrationFiles)
}

func migrationsIn(fsys fs.FS) []string {
	names, err := fs.Glob(fsys, "migrations/*.sql")
	if err != nil {
		panic(fmt.Sprintf("store: the migrations pattern is malformed: %v", err))
	}
	slices.Sort(names)
	sqls := make([]string, len(names))
	for i, name := range names {
		if want := fmt.Sprintf("%04d_", i+1); !strings.HasPrefix(path.Base(name), want) {
			panic(fmt.Sprintf("store: migration %s is out of sequence: expected its name to start with %s", name, want))
		}
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			panic(fmt.Sprintf("store: migration %s is embedded but unreadable: %v", name, err))
		}
		sqls[i] = string(b)
	}
	return sqls
}

// migrate brings the database's schema up to the version of the last of all, in one transaction. The version is
// kept in SQLite's user_version.
func migrate(ctx context.Context, db *sql.DB, all []string) error {
	// Read first without a transaction: a database already up to date is opened without taking the write lock.
	version, err := schemaVersion(ctx, db, len(all))
	if err != nil || version == len(all) {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start the schema migration: %w", err)
	}
	defer tx.Rollback()
	// Read again under the lock: another process may have migrated in between.
	if version, err = schemaVersion(ctx, tx, len(all)); err != nil || version == len(all) {
		return err
	}
	for i := version; i < len(all); i++ {
		if _, err := tx.ExecContext(ctx, all[i]); err != nil {
			return fmt.Errorf("migrate the schema to version %d: %w", i+1, err)
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", len(all))); err != nil {
		return fmt.Errorf("record schema version %d: %w", len(all), err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit the schema migration: %w", err)
	}
	return nil
}

// schemaVersion reads the database's schema version, refusing one newer than known.
func schemaVersion(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, known int) (int, error) {
	var version int
	if err := q.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return 0, fmt.Errorf("read the schema version: %w", err)
	}
	if version > known {
		return 0, fmt.Errorf("the database's schema is version %d, newer than this program knows (%d): use a newer docslice-app", version, known)
	}
	return version, nil
}

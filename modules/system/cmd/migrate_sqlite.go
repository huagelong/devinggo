package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
)

func sqliteFilePath(path string) (string, error) {
	if strings.HasPrefix(path, "file:") {
		uri, err := url.Parse(path)
		if err != nil {
			return "", fmt.Errorf("parse SQLite database path: %w", err)
		}
		mode := uri.Query().Get("mode")
		if mode == "memory" || mode == "ro" {
			return "", nil
		}
		path = uri.Path
		if uri.Opaque != "" {
			path, err = url.PathUnescape(uri.Opaque)
			if err != nil {
				return "", fmt.Errorf("parse SQLite database path: %w", err)
			}
		}
		// A Windows file URI uses /C:/path, while the local path is C:/path.
		if strings.HasPrefix(path, "/") && filepath.VolumeName(path[1:]) != "" {
			path = path[1:]
		}
	}
	if path == ":memory:" {
		return "", nil
	}
	return path, nil
}

func prepareSQLiteDirectory(path string) error {
	path, err := sqliteFilePath(path)
	if err != nil {
		return err
	}
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return fmt.Errorf("create SQLite data directory %q: %w", dir, err)
	}
	return nil
}

func initializeMissingSQLite(ctx context.Context, db gdb.DB) error {
	config := db.GetConfig()
	if config.Type != "sqlite" {
		return nil
	}
	path, err := sqliteFilePath(config.Name)
	if err != nil || path == "" {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check SQLite database file %q: %w", path, err)
	}
	migration, err := migrateDB(ctx, db)
	if err != nil {
		return fmt.Errorf("initialize SQLite database %q: %w", path, err)
	}
	upErr := migration.Up()
	if errors.Is(upErr, migrate.ErrNoChange) {
		upErr = nil
	}
	sourceErr, driverErr := migration.Close()
	if err := errors.Join(upErr, sourceErr, driverErr); err != nil {
		return fmt.Errorf("initialize SQLite database %q: %w", path, err)
	}
	g.Log().Infof(ctx, "SQLite database initialized: %s", path)
	return nil
}

// sqliteMigrationDriver uses GoFrame's SQLite connection. The upstream
// golang-migrate SQLite driver registers a second database/sql driver named sqlite.
type sqliteMigrationDriver struct {
	conn *sql.Conn
}

func openSQLiteMigration(ctx context.Context, conn *sql.Conn) (*sqliteMigrationDriver, error) {
	_, err := conn.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS system_migrations (version INTEGER PRIMARY KEY, dirty BOOLEAN NOT NULL)")
	if err != nil {
		return nil, err
	}
	return &sqliteMigrationDriver{conn: conn}, nil
}

func (d *sqliteMigrationDriver) Open(string) (database.Driver, error) {
	return nil, errors.New("SQLite migrations require a GoFrame connection")
}

func (d *sqliteMigrationDriver) Close() error {
	return d.conn.Close()
}

func (d *sqliteMigrationDriver) Lock() error {
	_, err := d.conn.ExecContext(context.Background(), "BEGIN IMMEDIATE")
	return err
}

func (d *sqliteMigrationDriver) Unlock() error {
	ctx := context.Background()
	_, err := d.conn.ExecContext(ctx, "COMMIT")
	if err != nil {
		_, rollbackErr := d.conn.ExecContext(ctx, "ROLLBACK")
		return errors.Join(err, rollbackErr)
	}
	return nil
}

func (d *sqliteMigrationDriver) Run(migration io.Reader) error {
	script, err := io.ReadAll(migration)
	if err != nil {
		return err
	}
	ctx := context.Background()
	if _, err = d.conn.ExecContext(ctx, "SAVEPOINT migration_script"); err != nil {
		return err
	}
	_, err = d.conn.ExecContext(ctx, string(script))
	if err != nil {
		// Keep the dirty marker while discarding changes from the failed script.
		_, rollbackErr := d.conn.ExecContext(ctx, "ROLLBACK TO migration_script")
		err = errors.Join(err, rollbackErr)
	}
	_, releaseErr := d.conn.ExecContext(ctx, "RELEASE migration_script")
	return errors.Join(err, releaseErr)
}

func (d *sqliteMigrationDriver) SetVersion(version int, dirty bool) error {
	ctx := context.Background()
	if _, err := d.conn.ExecContext(ctx, "DELETE FROM system_migrations"); err != nil {
		return err
	}
	if version == database.NilVersion && !dirty {
		return nil
	}
	_, err := d.conn.ExecContext(ctx, "INSERT INTO system_migrations (version, dirty) VALUES (?, ?)", version, dirty)
	return err
}

func (d *sqliteMigrationDriver) Version() (int, bool, error) {
	version := database.NilVersion
	var dirty bool
	err := d.conn.QueryRowContext(context.Background(), "SELECT version, dirty FROM system_migrations").Scan(&version, &dirty)
	if errors.Is(err, sql.ErrNoRows) {
		return database.NilVersion, false, nil
	}
	return version, dirty, err
}

func (d *sqliteMigrationDriver) Drop() error {
	return errors.New("dropping the SQLite database is unsupported")
}

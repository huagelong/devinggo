package cmd

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/stretchr/testify/require"
)

func TestSQLiteMigrationCreatesDataDirectory(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	require.NoError(t, err)
	t.Chdir(repoRoot)

	path := filepath.Join(t.TempDir(), "nested", "data", "devinggo.sqlite")
	link := "sqlite::@file(" + filepath.ToSlash(path) + ")?busy_timeout=5000&journal_mode=WAL&foreign_keys=ON"
	db, err := gdb.New(gdb.ConfigNode{Link: link})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close(context.Background())) })

	migration, err := migrateDB(t.Context(), db)
	require.NoError(t, err)
	t.Cleanup(func() {
		sourceErr, driverErr := migration.Close()
		require.NoError(t, errors.Join(sourceErr, driverErr))
	})
	require.NoError(t, migration.Up())
	require.ErrorIs(t, migration.Up(), migrate.ErrNoChange)
	require.FileExists(t, path)
	version, dirty, err := migration.Version()
	require.NoError(t, err)
	require.Positive(t, version)
	require.False(t, dirty)
}

func TestInitializeMissingSQLite(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	require.NoError(t, err)
	t.Chdir(root)
	path := filepath.Join(t.TempDir(), "data", "devinggo.sqlite")
	db, err := gdb.New(gdb.ConfigNode{Link: "sqlite::@file(" + filepath.ToSlash(path) + ")"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close(context.Background())) })

	require.NoError(t, initializeMissingSQLite(t.Context(), db))
	require.FileExists(t, path)
	_, err = db.GetValue(t.Context(), "SELECT COUNT(*) FROM setting_crontab")
	require.NoError(t, err)

	_, err = db.Exec(t.Context(), "DROP TABLE system_migrations")
	require.NoError(t, err)
	require.NoError(t, initializeMissingSQLite(t.Context(), db))
	count, err := db.GetValue(t.Context(), "SELECT COUNT(*) FROM sqlite_schema WHERE name = 'system_migrations'")
	require.NoError(t, err)
	require.Zero(t, count.Int())
}

func TestSQLiteMigrationRollbackPreservesDirtyVersion(t *testing.T) {
	pool := openTestSQLite(t)
	migration := newTestSQLiteMigration(t, pool, fstest.MapFS{
		"1_setup.up.sql":  {Data: []byte("CREATE TABLE saved (id INTEGER PRIMARY KEY); INSERT INTO saved VALUES (1);")},
		"2_failed.up.sql": {Data: []byte("CREATE TABLE partial (id INTEGER PRIMARY KEY); INSERT INTO saved VALUES (2); INSERT INTO missing VALUES (1);")},
	})

	if err := migration.Up(); err == nil {
		t.Fatal("invalid SQL was accepted")
	}
	version, dirty, err := migration.Version()
	if err != nil || version != 2 || !dirty {
		t.Fatalf("migration version = %d, dirty = %v, err = %v", version, dirty, err)
	}

	var rows, partial int
	if err := pool.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM saved").Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("rows from successful migration = %d, err = %v", rows, err)
	}
	if err := pool.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM sqlite_schema WHERE name = 'partial'").Scan(&partial); err != nil || partial != 0 {
		t.Fatalf("tables from failed migration = %d, err = %v", partial, err)
	}
	var dirtyError migrate.ErrDirty
	if err := migration.Up(); !errors.As(err, &dirtyError) || dirtyError.Version != 2 {
		t.Fatalf("retry returned %v, want dirty version 2", err)
	}
}

func TestSQLiteConcurrentMigrationsUseFileLock(t *testing.T) {
	pool := openTestSQLite(t)
	files := fstest.MapFS{
		"1_setup.up.sql": {Data: []byte("CREATE TABLE saved (id INTEGER PRIMARY KEY); INSERT INTO saved VALUES (1);")},
	}
	first := newTestSQLiteMigration(t, pool, files)
	second := newTestSQLiteMigration(t, pool, files)
	results := make(chan error, 2)
	go func() { results <- first.Up() }()
	go func() { results <- second.Up() }()

	successful := 0
	for range 2 {
		err := <-results
		if err == nil {
			successful++
		} else if !errors.Is(err, migrate.ErrNoChange) {
			t.Errorf("unexpected migration error: %v", err)
		}
	}
	if successful != 1 {
		t.Fatalf("successful migrations = %d, want 1", successful)
	}
}

func TestSQLiteProductionMigrationsRoundTrip(t *testing.T) {
	pool := openTestSQLite(t)
	dir := filepath.Join("..", "..", "..", "resource", "migrations", "sqlite")
	migration := newTestSQLiteMigration(t, pool, os.DirFS(dir))

	if err := migration.Steps(1); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.ExecContext(t.Context(), "INSERT INTO code_gen_tables (id, table_name) VALUES (42, 'fixture'), (100, 'deleted'); DELETE FROM code_gen_tables WHERE id = 100; INSERT INTO code_gen_fields (table_id, column_name, column_type) VALUES (42, 'name', 'text')"); err != nil {
		t.Fatal(err)
	}
	if err := migration.Up(); err != nil {
		t.Fatal(err)
	}
	if err := migration.Up(); !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("repeat migration returned %v, want no change", err)
	}

	var source string
	if err := pool.QueryRowContext(t.Context(), "SELECT source FROM code_gen_tables WHERE table_name = 'fixture'").Scan(&source); err != nil || source != "default" {
		t.Fatalf("fixture source = %q, err = %v", source, err)
	}
	var joinedID int64
	if err := pool.QueryRowContext(t.Context(), "SELECT t.id FROM code_gen_tables t JOIN code_gen_fields f ON t.id = f.table_id WHERE t.table_name = 'fixture' AND f.column_name = 'name'").Scan(&joinedID); err != nil || joinedID != 42 {
		t.Fatalf("fixture field linked to table %d, err = %v", joinedID, err)
	}
	var sequence int64
	if err := pool.QueryRowContext(t.Context(), "SELECT seq FROM sqlite_sequence WHERE name = 'code_gen_tables'").Scan(&sequence); err != nil || sequence != 100 {
		t.Fatalf("fixture table sequence = %d, err = %v", sequence, err)
	}
	var lockRows int
	if err := pool.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM live_plugin_admin_lock WHERE id = 1").Scan(&lockRows); err != nil || lockRows != 1 {
		t.Fatalf("plugin administration lock rows = %d, err = %v", lockRows, err)
	}

	if err := migration.Down(); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := pool.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM sqlite_schema WHERE type = 'table' AND name NOT IN ('system_migrations', 'sqlite_sequence')").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("tables remaining after rollback = %d, err = %v", remaining, err)
	}
	if err := migration.Up(); err != nil {
		t.Fatalf("reapplying production migrations: %v", err)
	}
}

func openTestSQLite(t *testing.T) *sql.DB {
	t.Helper()
	pool, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.sqlite")+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	return pool
}

func newTestSQLiteMigration(t *testing.T, pool *sql.DB, files fs.FS) *migrate.Migrate {
	t.Helper()
	conn, err := pool.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	driver, err := openSQLiteMigration(t.Context(), conn)
	if err != nil {
		_ = conn.Close()
		t.Fatal(err)
	}
	source, err := iofs.New(files, ".")
	if err != nil {
		_ = driver.Close()
		t.Fatal(err)
	}
	migration, err := migrate.NewWithInstance("iofs", source, "sqlite", driver)
	if err != nil {
		_ = source.Close()
		_ = driver.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		sourceErr, driverErr := migration.Close()
		if err := errors.Join(sourceErr, driverErr); err != nil {
			t.Error(err)
		}
	})
	return migration
}

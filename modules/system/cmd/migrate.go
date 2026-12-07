// Package cmd
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	gfmysql "github.com/gogf/gf/contrib/drivers/mysql/v2"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

var (
	MigrateUp = &gcmd.Command{
		Name:        "migrate:up",
		Brief:       "migrate:up [-n N] Apply all or N up migrations",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			initCommandConfig(ctx, parser)

			m, err := migrateDB(ctx, g.DB())
			if err != nil {
				return err
			}
			defer m.Close()
			if opts := gcmd.GetOpt("n"); opts != nil {
				if limit := opts.Int(); limit >= 0 {
					return m.Steps(limit)
				}
				return nil
			}
			if err := m.Up(); errors.Is(err, migrate.ErrNoChange) {
				g.Log().Info(ctx, "database migrations already up to date")
				return nil
			} else if err != nil {
				return err
			}
			g.Log().Info(ctx, "database migrations applied")
			return nil
		},
	}

	MigrateDown = &gcmd.Command{
		Name:        "migrate:down",
		Brief:       "migrate:down [-n N] Apply all or N down migrations",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			initCommandConfig(ctx, parser)
			opts := gcmd.GetOpt("n")
			m, err := migrateDB(ctx, g.DB())
			if err != nil {
				return err
			}
			if opts == nil {
				if err := m.Down(); err != nil {
					defer m.Close()
					return err
				} else {
					g.Log().Debug(ctx, "migrations database down success")
				}
			} else {
				limit := opts.Int()
				if limit >= 0 {
					if err := m.Steps(-limit); err != nil {
						defer m.Close()
						return err
					} else {
						g.Log().Debug(ctx, "migrations database down success")
					}
				}
			}
			defer m.Close()
			return
		},
	}

	MigrateGoto = &gcmd.Command{
		Name:        "migrate:goto",
		Brief:       "migrate:goto -v version Migrate to version v",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			initCommandConfig(ctx, parser)
			opts := gcmd.GetOpt("v")
			m, err := migrateDB(ctx, g.DB())
			if err != nil {
				return err
			}
			if opts == nil {
				defer m.Close()
				return gerror.New("version must input")
			} else {
				v := opts.Uint()
				if err := m.Migrate(v); err != nil {
					defer m.Close()
					return err
				} else {
					g.Log().Debug(ctx, "migrations database down success")
				}
			}
			defer m.Close()
			return
		},
	}

	MigrateForce = &gcmd.Command{
		Name:        "migrate:force",
		Brief:       "migrate:force v version  Set version V but don't run migration (ignores dirty state)",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			initCommandConfig(ctx, parser)
			opts := gcmd.GetOpt("v")
			g.Log().Debug(ctx, "opts:", gcmd.GetOptAll())
			m, err := migrateDB(ctx, g.DB())
			if err != nil {
				return err
			}
			if opts == nil {
				defer m.Close()
				return gerror.New("version must input")
			} else {
				v := opts.Int()
				if err := m.Force(v); err != nil {
					defer m.Close()
					return err
				} else {
					g.Log().Debug(ctx, "migrations database force success")
				}
			}
			defer m.Close()
			return
		},
	}

	MigrateCreate = &gcmd.Command{
		Name:        "migrate:create",
		Brief:       "migrate:create -name name Create a set of timestamped up/down migrations titled NAME",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			initCommandConfig(ctx, parser)
			opts := gcmd.GetOpt("name")
			if opts == nil {
				return gerror.New("migrate name must input")
			} else {
				name := opts.String()
				var version string

				directory, err := migrationDirectory(g.DB().GetConfig().Type)
				if err != nil {
					return err
				}

				dir := filepath.Clean(directory)
				ext := ".sql"
				startTime := time.Now()
				timezone, err := time.LoadLocation("UTC")
				if err != nil {
					g.Log().Panic(ctx, err)
				}
				version = startTime.In(timezone).Format("20060102150405")

				versionGlob := filepath.Join(dir, version+"_*"+ext)
				matches, err := filepath.Glob(versionGlob)

				if err != nil {
					g.Log().Panic(ctx, err)
				}

				if len(matches) > 0 {
					g.Log().Panic(ctx, "duplicate migration version:", version)
				}

				if err = os.MkdirAll(dir, os.ModePerm); err != nil {
					return err
				}

				for _, direction := range []string{"up", "down"} {
					basename := fmt.Sprintf("%s_%s.%s%s", version, name, direction, ext)
					filename := filepath.Join(dir, basename)

					if err = createFile(filename); err != nil {
						return err
					}
					absPath, _ := filepath.Abs(filename)
					g.Log().Debug(ctx, absPath)
				}
			}
			return
		},
	}
)

func createFile(filename string) error {
	f, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0666)

	if err != nil {
		return err
	}

	return f.Close()
}

func migrationDirectory(dbType string) (string, error) {
	switch dbType {
	case "pgsql":
		return "resource/migrations", nil
	case "mysql", "sqlite":
		return "resource/migrations/" + dbType, nil
	default:
		return "", fmt.Errorf("migrations do not support database type %q", dbType)
	}
}

func migrateDB(ctx context.Context, db gdb.DB) (*migrate.Migrate, error) {
	config := *db.GetConfig()
	dir, err := migrationDirectory(config.Type)
	if err != nil {
		return nil, err
	}

	if config.Type == "sqlite" {
		if err := prepareSQLiteDirectory(config.Name); err != nil {
			return nil, err
		}
	}

	const table = "system_migrations"
	var driver database.Driver
	if config.Type == "mysql" {
		// MySQL executes multi-statement migrations through a dedicated pool.
		extra, err := url.ParseQuery(config.Extra)
		if err != nil {
			return nil, fmt.Errorf("parse MySQL migration connection options: %w", err)
		}
		extra.Set("multiStatements", "true")
		config.Extra = extra.Encode()
		pool, err := (&gfmysql.Driver{}).Open(&config)
		if err != nil {
			return nil, fmt.Errorf("open MySQL migration database: %w", err)
		}
		driver, err = mysql.WithInstance(pool, &mysql.Config{MigrationsTable: table})
		if err != nil {
			pool.Close()
			return nil, fmt.Errorf("initialize MySQL migration driver: %w", err)
		}
	} else {
		pool, err := db.Master()
		if err != nil {
			return nil, fmt.Errorf("open %s migration database: %w", config.Type, err)
		}
		conn, err := pool.Conn(ctx)
		if err != nil {
			return nil, fmt.Errorf("connect to %s migration database: %w", config.Type, err)
		}
		if config.Type == "sqlite" {
			driver, err = openSQLiteMigration(ctx, conn)
		} else {
			driver, err = postgres.WithConnection(ctx, conn, &postgres.Config{MigrationsTable: table})
		}
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("initialize %s migration driver: %w", config.Type, err)
		}
	}

	m, err := migrate.NewWithDatabaseInstance("file://"+dir, config.Type, driver)
	if err != nil {
		driver.Close()
		return nil, fmt.Errorf("open migration directory %s: %w", dir, err)
	}
	return m, nil
}

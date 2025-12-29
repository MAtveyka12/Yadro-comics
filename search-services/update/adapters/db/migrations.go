package db

import (
	"database/sql"
	"embed"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func (db *DB) Migrate() error {
	db.log.Debug("running migration")

	files, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return err
	}

	config := db.pool.Config()
	connStr := config.ConnString()
	sqlDB, err := sql.Open("pgx", connStr)

	if err != nil {
		return err
	}

	defer func() {
		if err := sqlDB.Close(); err != nil {
			db.log.Error("Failed to close SQL database:", "error", err)
		}
	}()

	driver, err := pgx.WithInstance(sqlDB, &pgx.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithInstance("iofs", files, "pgx", driver)
	if err != nil {
		return err
	}

	err = m.Up()

	if err != nil {
		if err != migrate.ErrNoChange {
			db.log.Error("migration failed", "error", err)
			return err
		}

		db.log.Debug("migration did not change anything")
	}

	db.log.Debug("migration finished")

	return nil
}

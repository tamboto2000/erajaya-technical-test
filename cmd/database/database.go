package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/vinovest/sqlx"
)

func Connect(connStr string) (*sql.DB, error) {
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL database error: %v", err)
	}

	return db, nil
}

func NewDBx(db *sql.DB) *sqlx.DB {
	dbx := sqlx.NewDb(db, "pgx")
	return dbx
}

type Migration struct {
	provider *goose.Provider
}

func NewMigration(db *sql.DB, dirPath string) (*Migration, error) {
	dirFs := os.DirFS(dirPath)
	provider, err := goose.NewProvider(goose.DialectPostgres, db, dirFs)
	if err != nil {
		return nil, fmt.Errorf("instantiating migration error: %v", err)
	}

	return &Migration{provider: provider}, nil
}

func (m *Migration) Up(ctx context.Context) error {
	_, err := m.provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("database migration up error: %v", err)
	}

	return nil
}

func (m *Migration) Down(ctx context.Context) error {
	_, err := m.provider.Down(ctx)
	if err != nil {
		return fmt.Errorf("database migration down error: %v", err)
	}

	return nil
}

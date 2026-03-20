package lib

import (
	"context"
	"database/sql"
)

type Database interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	StartTx(ctx context.Context, fn func(txCtx context.Context) error) error
	GetDriver(ctx context.Context) Driver
	GetDB() *sql.DB
}

type Driver interface {
	GetContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	SelectContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	NamedExecContext(ctx context.Context, query string, arg interface{}) (sql.Result, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
}

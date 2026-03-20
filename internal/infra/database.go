package infra

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type database struct {
	logger *slog.Logger
	*sqlx.DB
}

func NewDatabase(logger *slog.Logger, env lib.Env) (lib.Database, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		env.GetDBUser(),
		env.GetDBPass(),
		env.GetDBHost(),
		env.GetDBPort(),
		env.GetDBName(),
		env.GetDBSSLMode(),
	)

	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, lib.Wrap(err, "sqlx.Open")
	}

	return &database{logger: logger, DB: db}, nil
}

// GetDB implements port.Database.
func (db *database) GetDB() *sql.DB {
	return db.DB.DB
}

// Start implements port.Database.
func (db *database) Start(ctx context.Context) error {
	if err := db.Ping(); err != nil {
		return lib.Wrap(err, "db.Ping")
	}
	db.logger.Info("[DB] database connected")
	return nil
}

// Stop implements port.Database.
func (db *database) Stop(ctx context.Context) error {
	if err := db.Close(); err != nil {
		return lib.Wrap(err, "db.Close")
	}
	db.logger.Info("[DB] database disconnected")
	return nil
}

type txKey struct{}

// StartTx implements port.Database.
func (db *database) StartTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*sqlx.Tx); ok {
		return fn(ctx)
	}

	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return lib.Wrap(err, "db.BeginTxx")
	}
	defer func() {
		// if tx is already committed, tx.Rollback() will not effect
		tx.Rollback()
	}()

	if callbackErr := fn(context.WithValue(ctx, txKey{}, tx)); callbackErr != nil {
		if err := tx.Rollback(); err != nil {
			return lib.Wrap(err, "tx.Rollback", slog.String("reason", callbackErr.Error()))
		}
		return lib.Wrap(callbackErr, "fn")
	}

	// when ctx is canceled, tx.Commit() will return sql.ErrTxDone
	if err := tx.Commit(); err != nil {
		return lib.Wrap(err, "tx.Commit")
	}

	return nil
}

// GetDriver implements port.Database.
func (db *database) GetDriver(ctx context.Context) lib.Driver {
	if tx, ok := ctx.Value(txKey{}).(*sqlx.Tx); ok {
		return tx
	}
	return db
}

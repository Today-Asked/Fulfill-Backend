package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
	"github.com/Today-Asked/Fulfill-Backend/internal/modules/identity/domain"
)

type postgresRepository struct {
	db lib.Database
}

type userRow struct {
	ID        int64          `db:"id"`
	Email     sql.NullString `db:"email"`
	Phone     sql.NullString `db:"phone"`
	Username  sql.NullString `db:"username"`
	Name      string         `db:"name"`
	AvatarURL sql.NullString `db:"avatar_url"`
	Bio       sql.NullString `db:"bio"`
	CreatedAt sql.NullTime   `db:"created_at"`
	UpdatedAt sql.NullTime   `db:"updated_at"`
	DeletedAt sql.NullTime   `db:"deleted_at"`
}

func NewPostgresRepository(db lib.Database) domain.Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.GetDriver(ctx).GetContext(
		ctx,
		&exists,
		`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`,
		email,
	)
	if err != nil {
		return false, lib.Wrap(err, "driver.GetContext")
	}
	return exists, nil
}

func (r *postgresRepository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	var exists bool
	err := r.db.GetDriver(ctx).GetContext(
		ctx,
		&exists,
		`SELECT EXISTS(SELECT 1 FROM users WHERE phone = $1 AND deleted_at IS NULL)`,
		phone,
	)
	if err != nil {
		return false, lib.Wrap(err, "driver.GetContext")
	}
	return exists, nil
}

func (r *postgresRepository) Create(ctx context.Context, params domain.CreateUserParams) (*domain.User, error) {
	driver := r.db.GetDriver(ctx)
	row := driver.QueryRowContext(
		ctx,
		`INSERT INTO users (email, phone, username, name, password_hash)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, email, phone, username, name, avatar_url, bio, created_at, updated_at, deleted_at`,
		params.Email,
		params.Phone,
		params.Username,
		params.Name,
		params.PasswordHash,
	)

	var record userRow
	err := row.Scan(
		&record.ID,
		&record.Email,
		&record.Phone,
		&record.Username,
		&record.Name,
		&record.AvatarURL,
		&record.Bio,
		&record.CreatedAt,
		&record.UpdatedAt,
		&record.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, lib.Wrap(err, "row.Scan")
		}
		return nil, lib.Wrap(err, "row.Scan")
	}

	return mapUserRow(record), nil
}

func mapUserRow(row userRow) *domain.User {
	return &domain.User{
		ID:        row.ID,
		Email:     nullableString(row.Email),
		Phone:     nullableString(row.Phone),
		Username:  nullableString(row.Username),
		Name:      row.Name,
		AvatarURL: nullableString(row.AvatarURL),
		Bio:       nullableString(row.Bio),
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
		DeletedAt: nullableTime(row.DeletedAt),
	}
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func nullableTime(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

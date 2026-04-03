package repository

import (
	"context"
	"database/sql"
	"errors"

	"lab2/internal/models"
)

var ErrNotFound = errors.New("not found")

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	const query = `
        SELECT id, username, full_name, password_hash, is_admin, created_at, updated_at
        FROM users
        WHERE username = ?
    `

	user, err := scanUser(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, username).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, ErrNotFound
		}

		return models.User{}, err
	}

	return user, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id int64) (models.User, error) {
	const query = `
        SELECT id, username, full_name, password_hash, is_admin, created_at, updated_at
        FROM users
        WHERE id = ?
    `

	user, err := scanUser(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, id).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, ErrNotFound
		}

		return models.User{}, err
	}

	return user, nil
}

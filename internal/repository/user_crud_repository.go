package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"lab2/internal/models"
)

func (r *Repository) ListUsers(ctx context.Context) ([]models.User, error) {
	const query = `
        SELECT id, username, full_name, password_hash, is_admin, created_at, updated_at
        FROM users
        ORDER BY id ASC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		user, err := scanUser(rows.Scan)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *Repository) CreateUser(ctx context.Context, user models.User) (models.User, error) {
	const query = `
        INSERT INTO users (username, full_name, password_hash, is_admin, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)
        RETURNING id, username, full_name, password_hash, is_admin, created_at, updated_at
    `

	now := time.Now().UTC()
	created, err := scanUser(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			user.Username,
			user.FullName,
			user.PasswordHash,
			user.IsAdmin,
			now,
			now,
		).Scan(dest...)
	})
	if err != nil {
		return models.User{}, err
	}

	return created, nil
}

func (r *Repository) UpdateUser(ctx context.Context, user models.User) (models.User, error) {
	const query = `
        UPDATE users
        SET username = ?,
            full_name = ?,
            password_hash = ?,
            is_admin = ?,
            updated_at = ?
        WHERE id = ?
        RETURNING id, username, full_name, password_hash, is_admin, created_at, updated_at
    `

	now := time.Now().UTC()
	updated, err := scanUser(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			user.Username,
			user.FullName,
			user.PasswordHash,
			user.IsAdmin,
			now,
			user.ID,
		).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, ErrNotFound
		}

		return models.User{}, err
	}

	return updated, nil
}

func (r *Repository) DeleteUser(ctx context.Context, id int64) error {
	const query = `DELETE FROM users WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func scanUser(scan func(dest ...any) error) (models.User, error) {
	var user models.User
	var isAdminRaw any
	var createdAtRaw any
	var updatedAtRaw any

	err := scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.PasswordHash,
		&isAdminRaw,
		&createdAtRaw,
		&updatedAtRaw,
	)
	if err != nil {
		return models.User{}, err
	}

	isAdmin, err := parseSQLiteBool(isAdminRaw)
	if err != nil {
		return models.User{}, fmt.Errorf("parse is_admin: %w", err)
	}

	createdAt, err := parseSQLiteTime(createdAtRaw)
	if err != nil {
		return models.User{}, fmt.Errorf("parse created_at: %w", err)
	}

	updatedAt, err := parseSQLiteTime(updatedAtRaw)
	if err != nil {
		return models.User{}, fmt.Errorf("parse updated_at: %w", err)
	}

	user.IsAdmin = isAdmin
	user.CreatedAt = createdAt.UTC()
	user.UpdatedAt = updatedAt.UTC()

	return user, nil
}

func parseSQLiteBool(value any) (bool, error) {
	switch v := value.(type) {
	case bool:
		return v, nil
	case int64:
		return v != 0, nil
	case int:
		return v != 0, nil
	case int32:
		return v != 0, nil
	case int16:
		return v != 0, nil
	case int8:
		return v != 0, nil
	case uint64:
		return v != 0, nil
	case uint:
		return v != 0, nil
	case []byte:
		return parseSQLiteBoolString(string(v))
	case string:
		return parseSQLiteBoolString(v)
	default:
		return false, fmt.Errorf("unsupported bool type %T", value)
	}
}

func parseSQLiteBoolString(value string) (bool, error) {
	if value == "1" || value == "true" || value == "TRUE" {
		return true, nil
	}
	if value == "0" || value == "false" || value == "FALSE" {
		return false, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err == nil {
		return parsed, nil
	}

	return false, err
}

func parseSQLiteTime(value any) (time.Time, error) {
	switch v := value.(type) {
	case time.Time:
		return v, nil
	case string:
		return parseSQLiteTimeString(v)
	case []byte:
		return parseSQLiteTimeString(string(v))
	default:
		return time.Time{}, fmt.Errorf("unsupported time type %T", value)
	}
}

func parseSQLiteTimeString(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		sqliteDateTimeLayout,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02T15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.9999999 -0700 MST",
	}

	var lastErr error
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
		lastErr = err
	}

	return time.Time{}, lastErr
}

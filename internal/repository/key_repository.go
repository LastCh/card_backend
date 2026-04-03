package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"lab2/internal/models"
)

func (r *Repository) ListKeys(ctx context.Context) ([]models.CardKey, error) {
	const query = `
        SELECT id, key_name, key_value, version, created_at, updated_at
        FROM card_keys
        ORDER BY id ASC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keys := make([]models.CardKey, 0)
	for rows.Next() {
		key, err := scanKey(rows.Scan)
		if err != nil {
			return nil, err
		}

		keys = append(keys, key)
	}

	return keys, rows.Err()
}

func (r *Repository) GetKeyByID(ctx context.Context, id int64) (models.CardKey, error) {
	const query = `
        SELECT id, key_name, key_value, version, created_at, updated_at
        FROM card_keys
        WHERE id = ?
    `

	key, err := scanKey(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, id).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.CardKey{}, ErrNotFound
		}

		return models.CardKey{}, err
	}

	return key, nil
}

func (r *Repository) CreateKey(ctx context.Context, key models.CardKey) (models.CardKey, error) {
	const query = `
        INSERT INTO card_keys (key_name, key_value, version)
        VALUES (?, ?, ?)
        RETURNING id, key_name, key_value, version, created_at, updated_at
    `

	created, err := scanKey(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			key.KeyName,
			key.KeyValue,
			key.Version,
		).Scan(dest...)
	})
	if err != nil {
		return models.CardKey{}, err
	}

	return created, nil
}

func (r *Repository) UpdateKey(ctx context.Context, key models.CardKey) (models.CardKey, error) {
	const query = `
        UPDATE card_keys
        SET key_name = ?,
            key_value = ?,
            version = ?,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = ?
        RETURNING id, key_name, key_value, version, created_at, updated_at
    `

	updated, err := scanKey(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			key.KeyName,
			key.KeyValue,
			key.Version,
			key.ID,
		).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.CardKey{}, ErrNotFound
		}

		return models.CardKey{}, err
	}

	return updated, nil
}

func (r *Repository) DeleteKey(ctx context.Context, id int64) error {
	const query = `DELETE FROM card_keys WHERE id = ?`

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

func scanKey(scan func(dest ...any) error) (models.CardKey, error) {
	var key models.CardKey
	var createdAtRaw string
	var updatedAtRaw string

	err := scan(
		&key.ID,
		&key.KeyName,
		&key.KeyValue,
		&key.Version,
		&createdAtRaw,
		&updatedAtRaw,
	)
	if err != nil {
		return models.CardKey{}, err
	}

	createdAt, err := time.Parse(sqliteDateTimeLayout, createdAtRaw)
	if err != nil {
		return models.CardKey{}, err
	}

	updatedAt, err := time.Parse(sqliteDateTimeLayout, updatedAtRaw)
	if err != nil {
		return models.CardKey{}, err
	}

	key.CreatedAt = createdAt.UTC()
	key.UpdatedAt = updatedAt.UTC()

	return key, nil
}

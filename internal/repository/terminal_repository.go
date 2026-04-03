package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"lab2/internal/models"
)

const sqliteDateTimeLayout = "2006-01-02 15:04:05"

func (r *Repository) ListTerminals(ctx context.Context) ([]models.Terminal, error) {
	const query = `
        SELECT id, serial_number, name, installation_address, description, created_at, updated_at
        FROM terminals
        ORDER BY id ASC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	terminals := make([]models.Terminal, 0)
	for rows.Next() {
		terminal, err := scanTerminal(rows.Scan)
		if err != nil {
			return nil, err
		}

		terminals = append(terminals, terminal)
	}

	return terminals, rows.Err()
}

func (r *Repository) GetTerminalByID(ctx context.Context, id int64) (models.Terminal, error) {
	const query = `
        SELECT id, serial_number, name, installation_address, description, created_at, updated_at
        FROM terminals
        WHERE id = ?
    `

	terminal, err := scanTerminal(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, id).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Terminal{}, ErrNotFound
		}

		return models.Terminal{}, err
	}

	return terminal, nil
}

func (r *Repository) CreateTerminal(ctx context.Context, terminal models.Terminal) (models.Terminal, error) {
	const query = `
        INSERT INTO terminals (serial_number, name, installation_address, description)
        VALUES (?, ?, ?, ?)
        RETURNING id, serial_number, name, installation_address, description, created_at, updated_at
    `

	created, err := scanTerminal(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			terminal.SerialNumber,
			terminal.Name,
			terminal.InstallationAddress,
			terminal.Description,
		).Scan(dest...)
	})
	if err != nil {
		return models.Terminal{}, err
	}

	return created, nil
}

func (r *Repository) UpdateTerminal(ctx context.Context, terminal models.Terminal) (models.Terminal, error) {
	const query = `
        UPDATE terminals
        SET serial_number = ?,
            name = ?,
            installation_address = ?,
            description = ?,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = ?
        RETURNING id, serial_number, name, installation_address, description, created_at, updated_at
    `

	updated, err := scanTerminal(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			terminal.SerialNumber,
			terminal.Name,
			terminal.InstallationAddress,
			terminal.Description,
			terminal.ID,
		).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Terminal{}, ErrNotFound
		}

		return models.Terminal{}, err
	}

	return updated, nil
}

func (r *Repository) DeleteTerminal(ctx context.Context, id int64) error {
	const query = `DELETE FROM terminals WHERE id = ?`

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

func scanTerminal(scan func(dest ...any) error) (models.Terminal, error) {
	var terminal models.Terminal
	var createdAtRaw string
	var updatedAtRaw string

	err := scan(
		&terminal.ID,
		&terminal.SerialNumber,
		&terminal.Name,
		&terminal.InstallationAddress,
		&terminal.Description,
		&createdAtRaw,
		&updatedAtRaw,
	)
	if err != nil {
		return models.Terminal{}, err
	}

	createdAt, err := time.Parse(sqliteDateTimeLayout, createdAtRaw)
	if err != nil {
		return models.Terminal{}, err
	}

	updatedAt, err := time.Parse(sqliteDateTimeLayout, updatedAtRaw)
	if err != nil {
		return models.Terminal{}, err
	}

	terminal.CreatedAt = createdAt.UTC()
	terminal.UpdatedAt = updatedAt.UTC()

	return terminal, nil
}

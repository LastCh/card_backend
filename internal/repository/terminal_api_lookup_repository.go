package repository

import (
	"context"
	"database/sql"
	"errors"

	"lab2/internal/models"
)

func (r *Repository) GetCardByNumber(ctx context.Context, cardNumber string) (models.Card, error) {
	const query = `
        SELECT id, card_number, balance, is_blocked, owner_name, key_id, created_at, updated_at
        FROM cards
        WHERE card_number = ?
    `

	card, err := scanCard(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, cardNumber).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Card{}, ErrNotFound
		}
		return models.Card{}, err
	}

	return card, nil
}

func (r *Repository) GetTerminalBySerialNumber(ctx context.Context, serial string) (models.Terminal, error) {
	const query = `
        SELECT id, serial_number, name, installation_address, description, created_at, updated_at
        FROM terminals
        WHERE serial_number = ?
    `

	terminal, err := scanTerminal(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, serial).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Terminal{}, ErrNotFound
		}
		return models.Terminal{}, err
	}

	return terminal, nil
}

package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"lab2/internal/models"
)

func (r *Repository) ListCards(ctx context.Context) ([]models.Card, error) {
	const query = `
        SELECT id, card_number, balance, is_blocked, owner_name, key_id, created_at, updated_at
        FROM cards
        ORDER BY id ASC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cards := make([]models.Card, 0)
	for rows.Next() {
		card, err := scanCard(rows.Scan)
		if err != nil {
			return nil, err
		}

		cards = append(cards, card)
	}

	return cards, rows.Err()
}

func (r *Repository) GetCardByID(ctx context.Context, id int64) (models.Card, error) {
	const query = `
        SELECT id, card_number, balance, is_blocked, owner_name, key_id, created_at, updated_at
        FROM cards
        WHERE id = ?
    `

	card, err := scanCard(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, id).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Card{}, ErrNotFound
		}

		return models.Card{}, err
	}

	return card, nil
}

func (r *Repository) CreateCard(ctx context.Context, card models.Card) (models.Card, error) {
	const query = `
        INSERT INTO cards (card_number, balance, is_blocked, owner_name, key_id)
        VALUES (?, ?, ?, ?, ?)
        RETURNING id, card_number, balance, is_blocked, owner_name, key_id, created_at, updated_at
    `

	created, err := scanCard(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			card.CardNumber,
			card.Balance,
			card.IsBlocked,
			card.OwnerName,
			card.KeyID,
		).Scan(dest...)
	})
	if err != nil {
		return models.Card{}, err
	}

	return created, nil
}

func (r *Repository) UpdateCard(ctx context.Context, card models.Card) (models.Card, error) {
	const query = `
        UPDATE cards
        SET card_number = ?,
            balance = ?,
            is_blocked = ?,
            owner_name = ?,
            key_id = ?,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = ?
        RETURNING id, card_number, balance, is_blocked, owner_name, key_id, created_at, updated_at
    `

	updated, err := scanCard(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			card.CardNumber,
			card.Balance,
			card.IsBlocked,
			card.OwnerName,
			card.KeyID,
			card.ID,
		).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Card{}, ErrNotFound
		}

		return models.Card{}, err
	}

	return updated, nil
}

func (r *Repository) DeleteCard(ctx context.Context, id int64) error {
	const query = `DELETE FROM cards WHERE id = ?`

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

func scanCard(scan func(dest ...any) error) (models.Card, error) {
	var card models.Card
	var isBlocked int64
	var createdAtRaw string
	var updatedAtRaw string

	err := scan(
		&card.ID,
		&card.CardNumber,
		&card.Balance,
		&isBlocked,
		&card.OwnerName,
		&card.KeyID,
		&createdAtRaw,
		&updatedAtRaw,
	)
	if err != nil {
		return models.Card{}, err
	}

	createdAt, err := time.Parse(sqliteDateTimeLayout, createdAtRaw)
	if err != nil {
		return models.Card{}, err
	}

	updatedAt, err := time.Parse(sqliteDateTimeLayout, updatedAtRaw)
	if err != nil {
		return models.Card{}, err
	}

	card.IsBlocked = isBlocked != 0
	card.CreatedAt = createdAt.UTC()
	card.UpdatedAt = updatedAt.UTC()

	return card, nil
}

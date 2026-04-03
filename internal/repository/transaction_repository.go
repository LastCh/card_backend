package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"lab2/internal/models"
)

func (r *Repository) ListTransactions(ctx context.Context) ([]models.Transaction, error) {
	const query = `
        SELECT id, amount, card_id, terminal_id, authorized, created_at
        FROM transactions
        ORDER BY id ASC
    `

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]models.Transaction, 0)
	for rows.Next() {
		transaction, err := scanTransaction(rows.Scan)
		if err != nil {
			return nil, err
		}

		transactions = append(transactions, transaction)
	}

	return transactions, rows.Err()
}

func (r *Repository) GetTransactionByID(ctx context.Context, id int64) (models.Transaction, error) {
	const query = `
        SELECT id, amount, card_id, terminal_id, authorized, created_at
        FROM transactions
        WHERE id = ?
    `

	transaction, err := scanTransaction(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, query, id).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Transaction{}, ErrNotFound
		}

		return models.Transaction{}, err
	}

	return transaction, nil
}

func (r *Repository) CreateTransaction(ctx context.Context, transaction models.Transaction) (models.Transaction, error) {
	const query = `
        INSERT INTO transactions (amount, card_id, terminal_id, authorized)
        VALUES (?, ?, ?, ?)
        RETURNING id, amount, card_id, terminal_id, authorized, created_at
    `

	created, err := scanTransaction(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			transaction.Amount,
			transaction.CardID,
			transaction.TerminalID,
			transaction.Authorized,
		).Scan(dest...)
	})
	if err != nil {
		return models.Transaction{}, err
	}

	return created, nil
}

func (r *Repository) UpdateTransaction(ctx context.Context, transaction models.Transaction) (models.Transaction, error) {
	const query = `
        UPDATE transactions
        SET amount = ?,
            card_id = ?,
            terminal_id = ?,
            authorized = ?
        WHERE id = ?
        RETURNING id, amount, card_id, terminal_id, authorized, created_at
    `

	updated, err := scanTransaction(func(dest ...any) error {
		return r.db.QueryRowContext(
			ctx,
			query,
			transaction.Amount,
			transaction.CardID,
			transaction.TerminalID,
			transaction.Authorized,
			transaction.ID,
		).Scan(dest...)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Transaction{}, ErrNotFound
		}

		return models.Transaction{}, err
	}

	return updated, nil
}

func (r *Repository) DeleteTransaction(ctx context.Context, id int64) error {
	const query = `DELETE FROM transactions WHERE id = ?`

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

func scanTransaction(scan func(dest ...any) error) (models.Transaction, error) {
	var transaction models.Transaction
	var authorized int64
	var createdAtRaw string

	err := scan(
		&transaction.ID,
		&transaction.Amount,
		&transaction.CardID,
		&transaction.TerminalID,
		&authorized,
		&createdAtRaw,
	)
	if err != nil {
		return models.Transaction{}, err
	}

	createdAt, err := time.Parse(sqliteDateTimeLayout, createdAtRaw)
	if err != nil {
		return models.Transaction{}, err
	}

	transaction.Authorized = authorized != 0
	transaction.CreatedAt = createdAt.UTC()

	return transaction, nil
}

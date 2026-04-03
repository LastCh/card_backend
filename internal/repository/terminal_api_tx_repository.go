package repository

import (
	"context"
	"database/sql"

	"lab2/internal/models"
)

func (r *Repository) AuthorizePayment(ctx context.Context, card models.Card, terminal models.Terminal, amount float64) (models.Transaction, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return models.Transaction{}, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	newBalance := card.Balance - amount
	if _, err = tx.ExecContext(ctx, `
        UPDATE cards
        SET balance = ?, updated_at = CURRENT_TIMESTAMP
        WHERE id = ?
    `, newBalance, card.ID); err != nil {
		return models.Transaction{}, err
	}

	transaction, err := scanTransaction(func(dest ...any) error {
		return tx.QueryRowContext(ctx, `
            INSERT INTO transactions (amount, card_id, terminal_id, authorized)
            VALUES (?, ?, ?, ?)
            RETURNING id, amount, card_id, terminal_id, authorized, created_at
        `, amount, card.ID, terminal.ID, true).Scan(dest...)
	})
	if err != nil {
		return models.Transaction{}, err
	}

	if err = tx.Commit(); err != nil {
		return models.Transaction{}, err
	}

	return transaction, nil
}

func (r *Repository) CreateDeclinedTransaction(ctx context.Context, cardID, terminalID int64, amount float64) (models.Transaction, error) {
	transaction, err := scanTransaction(func(dest ...any) error {
		return r.db.QueryRowContext(ctx, `
            INSERT INTO transactions (amount, card_id, terminal_id, authorized)
            VALUES (?, ?, ?, ?)
            RETURNING id, amount, card_id, terminal_id, authorized, created_at
        `, amount, cardID, terminalID, false).Scan(dest...)
	})
	if err != nil {
		return models.Transaction{}, err
	}

	return transaction, nil
}

func (r *Repository) ListAllKeys(ctx context.Context) ([]models.CardKey, error) {
	return r.ListKeys(ctx)
}

package service

import (
	"context"
	"fmt"

	"lab2/internal/models"
	"lab2/internal/repository"
)

type TransactionService struct {
	repo *repository.Repository
}

func NewTransactionService(repo *repository.Repository) *TransactionService {
	return &TransactionService{repo: repo}
}

func (s *TransactionService) List(ctx context.Context) ([]models.Transaction, error) {
	return s.repo.ListTransactions(ctx)
}

func (s *TransactionService) GetByID(ctx context.Context, id int64) (models.Transaction, error) {
	if id <= 0 {
		return models.Transaction{}, fmt.Errorf("invalid transaction id")
	}

	return s.repo.GetTransactionByID(ctx, id)
}

func (s *TransactionService) Create(ctx context.Context, transaction models.Transaction) (models.Transaction, error) {
	normalized, err := normalizeTransaction(transaction)
	if err != nil {
		return models.Transaction{}, err
	}

	return s.repo.CreateTransaction(ctx, normalized)
}

func (s *TransactionService) Update(ctx context.Context, transaction models.Transaction) (models.Transaction, error) {
	if transaction.ID <= 0 {
		return models.Transaction{}, fmt.Errorf("invalid transaction id")
	}

	normalized, err := normalizeTransaction(transaction)
	if err != nil {
		return models.Transaction{}, err
	}
	normalized.ID = transaction.ID

	return s.repo.UpdateTransaction(ctx, normalized)
}

func (s *TransactionService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid transaction id")
	}

	return s.repo.DeleteTransaction(ctx, id)
}

func normalizeTransaction(transaction models.Transaction) (models.Transaction, error) {
	if transaction.Amount <= 0 {
		return models.Transaction{}, fmt.Errorf("amount must be greater than zero")
	}
	if transaction.CardID <= 0 {
		return models.Transaction{}, fmt.Errorf("card_id must be greater than zero")
	}
	if transaction.TerminalID <= 0 {
		return models.Transaction{}, fmt.Errorf("terminal_id must be greater than zero")
	}

	return transaction, nil
}

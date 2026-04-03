package service

import (
	"context"
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

type TerminalPaymentRequest struct {
	TerminalSerial string  `json:"terminal_serial"`
	CardNumber     string  `json:"card_number"`
	Amount         float64 `json:"amount"`
}

type TerminalPaymentResponse struct {
	Authorized  bool                `json:"authorized"`
	Message     string              `json:"message"`
	Transaction *models.Transaction `json:"transaction,omitempty"`
	CardBalance float64             `json:"card_balance,omitempty"`
	TerminalID  int64               `json:"terminal_id,omitempty"`
	CardID      int64               `json:"card_id,omitempty"`
}

type TerminalAPIService struct {
	repo *repository.Repository
}

func NewTerminalAPIService(repo *repository.Repository) *TerminalAPIService {
	return &TerminalAPIService{repo: repo}
}

func (s *TerminalAPIService) AuthorizePayment(ctx context.Context, req TerminalPaymentRequest) (TerminalPaymentResponse, error) {
	req.TerminalSerial = strings.TrimSpace(req.TerminalSerial)
	req.CardNumber = strings.TrimSpace(req.CardNumber)

	if req.TerminalSerial == "" {
		return TerminalPaymentResponse{}, fmt.Errorf("terminal_serial is required")
	}
	if req.CardNumber == "" {
		return TerminalPaymentResponse{}, fmt.Errorf("card_number is required")
	}
	if req.Amount <= 0 {
		return TerminalPaymentResponse{}, fmt.Errorf("amount must be greater than zero")
	}

	terminal, err := s.repo.GetTerminalBySerialNumber(ctx, req.TerminalSerial)
	if err != nil {
		return TerminalPaymentResponse{}, err
	}

	card, err := s.repo.GetCardByNumber(ctx, req.CardNumber)
	if err != nil {
		return TerminalPaymentResponse{}, err
	}

	if card.IsBlocked {
		tx, txErr := s.repo.CreateDeclinedTransaction(ctx, card.ID, terminal.ID, req.Amount)
		if txErr != nil {
			return TerminalPaymentResponse{}, txErr
		}
		return TerminalPaymentResponse{Authorized: false, Message: "card is blocked", Transaction: &tx, CardBalance: card.Balance, TerminalID: terminal.ID, CardID: card.ID}, nil
	}

	if card.Balance < req.Amount {
		tx, txErr := s.repo.CreateDeclinedTransaction(ctx, card.ID, terminal.ID, req.Amount)
		if txErr != nil {
			return TerminalPaymentResponse{}, txErr
		}
		return TerminalPaymentResponse{Authorized: false, Message: "insufficient funds", Transaction: &tx, CardBalance: card.Balance, TerminalID: terminal.ID, CardID: card.ID}, nil
	}

	transaction, err := s.repo.AuthorizePayment(ctx, card, terminal, req.Amount)
	if err != nil {
		return TerminalPaymentResponse{}, err
	}

	return TerminalPaymentResponse{
		Authorized:  true,
		Message:     "payment authorized",
		Transaction: &transaction,
		CardBalance: card.Balance - req.Amount,
		TerminalID:  terminal.ID,
		CardID:      card.ID,
	}, nil
}

func (s *TerminalAPIService) LoadKeys(ctx context.Context, terminalSerial string) ([]models.CardKey, error) {
	if strings.TrimSpace(terminalSerial) == "" {
		return nil, fmt.Errorf("terminal_serial is required")
	}

	if _, err := s.repo.GetTerminalBySerialNumber(ctx, strings.TrimSpace(terminalSerial)); err != nil {
		return nil, err
	}

	return s.repo.ListAllKeys(ctx)
}

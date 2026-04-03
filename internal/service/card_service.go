package service

import (
	"context"
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

type CardService struct {
	repo *repository.Repository
}

func NewCardService(repo *repository.Repository) *CardService {
	return &CardService{repo: repo}
}

func (s *CardService) List(ctx context.Context) ([]models.Card, error) {
	return s.repo.ListCards(ctx)
}

func (s *CardService) GetByID(ctx context.Context, id int64) (models.Card, error) {
	if id <= 0 {
		return models.Card{}, fmt.Errorf("invalid card id")
	}

	return s.repo.GetCardByID(ctx, id)
}

func (s *CardService) Create(ctx context.Context, card models.Card) (models.Card, error) {
	normalized, err := normalizeCard(card)
	if err != nil {
		return models.Card{}, err
	}

	return s.repo.CreateCard(ctx, normalized)
}

func (s *CardService) Update(ctx context.Context, card models.Card) (models.Card, error) {
	if card.ID <= 0 {
		return models.Card{}, fmt.Errorf("invalid card id")
	}

	normalized, err := normalizeCard(card)
	if err != nil {
		return models.Card{}, err
	}
	normalized.ID = card.ID

	return s.repo.UpdateCard(ctx, normalized)
}

func (s *CardService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid card id")
	}

	return s.repo.DeleteCard(ctx, id)
}

func normalizeCard(card models.Card) (models.Card, error) {
	card.CardNumber = strings.TrimSpace(card.CardNumber)
	card.OwnerName = strings.TrimSpace(card.OwnerName)

	if card.CardNumber == "" {
		return models.Card{}, fmt.Errorf("card_number is required")
	}
	if card.OwnerName == "" {
		return models.Card{}, fmt.Errorf("owner_name is required")
	}
	if card.KeyID <= 0 {
		return models.Card{}, fmt.Errorf("key_id must be greater than zero")
	}
	if card.Balance < 0 {
		return models.Card{}, fmt.Errorf("balance must be greater than or equal to zero")
	}

	return card, nil
}

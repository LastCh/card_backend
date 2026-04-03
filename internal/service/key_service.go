package service

import (
	"context"
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

type KeyService struct {
	repo *repository.Repository
}

func NewKeyService(repo *repository.Repository) *KeyService {
	return &KeyService{repo: repo}
}

func (s *KeyService) List(ctx context.Context) ([]models.CardKey, error) {
	return s.repo.ListKeys(ctx)
}

func (s *KeyService) GetByID(ctx context.Context, id int64) (models.CardKey, error) {
	if id <= 0 {
		return models.CardKey{}, fmt.Errorf("invalid key id")
	}

	return s.repo.GetKeyByID(ctx, id)
}

func (s *KeyService) Create(ctx context.Context, key models.CardKey) (models.CardKey, error) {
	normalized, err := normalizeKey(key)
	if err != nil {
		return models.CardKey{}, err
	}

	return s.repo.CreateKey(ctx, normalized)
}

func (s *KeyService) Update(ctx context.Context, key models.CardKey) (models.CardKey, error) {
	if key.ID <= 0 {
		return models.CardKey{}, fmt.Errorf("invalid key id")
	}

	normalized, err := normalizeKey(key)
	if err != nil {
		return models.CardKey{}, err
	}
	normalized.ID = key.ID

	return s.repo.UpdateKey(ctx, normalized)
}

func (s *KeyService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid key id")
	}

	return s.repo.DeleteKey(ctx, id)
}

func normalizeKey(key models.CardKey) (models.CardKey, error) {
	key.KeyName = strings.TrimSpace(key.KeyName)
	key.KeyValue = strings.TrimSpace(key.KeyValue)

	if key.KeyName == "" {
		return models.CardKey{}, fmt.Errorf("key_name is required")
	}
	if key.KeyValue == "" {
		return models.CardKey{}, fmt.Errorf("key_value is required")
	}
	if key.Version <= 0 {
		return models.CardKey{}, fmt.Errorf("version must be greater than zero")
	}

	return key, nil
}

package service

import (
	"context"
	"fmt"
	"strings"

	"lab2/internal/models"
	"lab2/internal/repository"
)

type TerminalService struct {
	repo *repository.Repository
}

func NewTerminalService(repo *repository.Repository) *TerminalService {
	return &TerminalService{repo: repo}
}

func (s *TerminalService) List(ctx context.Context) ([]models.Terminal, error) {
	return s.repo.ListTerminals(ctx)
}

func (s *TerminalService) GetByID(ctx context.Context, id int64) (models.Terminal, error) {
	if id <= 0 {
		return models.Terminal{}, fmt.Errorf("invalid terminal id")
	}

	return s.repo.GetTerminalByID(ctx, id)
}

func (s *TerminalService) Create(ctx context.Context, terminal models.Terminal) (models.Terminal, error) {
	normalized, err := normalizeTerminal(terminal)
	if err != nil {
		return models.Terminal{}, err
	}

	return s.repo.CreateTerminal(ctx, normalized)
}

func (s *TerminalService) Update(ctx context.Context, terminal models.Terminal) (models.Terminal, error) {
	if terminal.ID <= 0 {
		return models.Terminal{}, fmt.Errorf("invalid terminal id")
	}

	normalized, err := normalizeTerminal(terminal)
	if err != nil {
		return models.Terminal{}, err
	}
	normalized.ID = terminal.ID

	return s.repo.UpdateTerminal(ctx, normalized)
}

func (s *TerminalService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid terminal id")
	}

	return s.repo.DeleteTerminal(ctx, id)
}

func normalizeTerminal(terminal models.Terminal) (models.Terminal, error) {
	terminal.SerialNumber = strings.TrimSpace(terminal.SerialNumber)
	terminal.Name = strings.TrimSpace(terminal.Name)
	terminal.InstallationAddress = strings.TrimSpace(terminal.InstallationAddress)
	terminal.Description = strings.TrimSpace(terminal.Description)

	if terminal.SerialNumber == "" {
		return models.Terminal{}, fmt.Errorf("serial_number is required")
	}
	if terminal.Name == "" {
		return models.Terminal{}, fmt.Errorf("name is required")
	}
	if terminal.InstallationAddress == "" {
		return models.Terminal{}, fmt.Errorf("installation_address is required")
	}

	return terminal, nil
}

package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"lab2/internal/auth"
	authpkg "lab2/internal/auth"
	"lab2/internal/models"
	"lab2/internal/repository"
)

var ErrForbidden = errors.New("forbidden")

type UserService struct {
	repo *repository.Repository
}

type UserInput struct {
	Username string
	FullName string
	Password string
	IsAdmin  bool
}

func NewUserService(repo *repository.Repository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) List(ctx context.Context, claims *authpkg.Claims) ([]models.User, error) {
	if claims == nil {
		return nil, ErrForbidden
	}

	if claims.IsAdmin {
		return s.repo.ListUsers(ctx)
	}

	user, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}

	return []models.User{user}, nil
}

func (s *UserService) GetByID(ctx context.Context, claims *authpkg.Claims, id int64) (models.User, error) {
	if id <= 0 {
		return models.User{}, fmt.Errorf("invalid user id")
	}
	if claims == nil {
		return models.User{}, ErrForbidden
	}
	if !claims.IsAdmin && claims.UserID != id {
		return models.User{}, ErrForbidden
	}

	return s.repo.GetUserByID(ctx, id)
}

func (s *UserService) Create(ctx context.Context, claims *authpkg.Claims, input UserInput) (models.User, error) {
	if claims == nil || !claims.IsAdmin {
		return models.User{}, ErrForbidden
	}

	normalized, err := normalizeUserInput(input)
	if err != nil {
		return models.User{}, err
	}
	if normalized.Password == "" {
		return models.User{}, fmt.Errorf("password is required")
	}

	hash, err := auth.HashPassword(normalized.Password)
	if err != nil {
		return models.User{}, err
	}

	return s.repo.CreateUser(ctx, models.User{
		Username:     normalized.Username,
		FullName:     normalized.FullName,
		PasswordHash: hash,
		IsAdmin:      normalized.IsAdmin,
	})
}

func (s *UserService) Update(ctx context.Context, claims *authpkg.Claims, targetID int64, input UserInput) (models.User, error) {
	if targetID <= 0 {
		return models.User{}, fmt.Errorf("invalid user id")
	}
	if claims == nil {
		return models.User{}, ErrForbidden
	}
	if !claims.IsAdmin && claims.UserID != targetID {
		return models.User{}, ErrForbidden
	}

	existing, err := s.repo.GetUserByID(ctx, targetID)
	if err != nil {
		return models.User{}, err
	}

	normalized, err := normalizeUserInput(input)
	if err != nil {
		return models.User{}, err
	}

	isAdmin := existing.IsAdmin
	if claims.IsAdmin {
		isAdmin = normalized.IsAdmin
	}

	hash := existing.PasswordHash
	if normalized.Password != "" {
		hash, err = auth.HashPassword(normalized.Password)
		if err != nil {
			return models.User{}, err
		}
	}

	return s.repo.UpdateUser(ctx, models.User{
		ID:           targetID,
		Username:     normalized.Username,
		FullName:     normalized.FullName,
		PasswordHash: hash,
		IsAdmin:      isAdmin,
	})
}

func (s *UserService) Delete(ctx context.Context, claims *authpkg.Claims, id int64) error {
	if id <= 0 {
		return fmt.Errorf("invalid user id")
	}
	if claims == nil || !claims.IsAdmin {
		return ErrForbidden
	}
	if claims.UserID == id {
		return fmt.Errorf("admin cannot delete current account")
	}

	return s.repo.DeleteUser(ctx, id)
}

func normalizeUserInput(input UserInput) (UserInput, error) {
	input.Username = strings.TrimSpace(input.Username)
	input.FullName = strings.TrimSpace(input.FullName)
	input.Password = strings.TrimSpace(input.Password)

	if input.Username == "" {
		return UserInput{}, fmt.Errorf("username is required")
	}
	if input.FullName == "" {
		return UserInput{}, fmt.Errorf("full_name is required")
	}

	return input, nil
}

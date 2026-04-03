package service

import (
	"context"
	"errors"

	"lab2/internal/auth"
	"lab2/internal/models"
	"lab2/internal/repository"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	repo *repository.Repository
	jwt  *auth.JWTManager
}

type LoginResult struct {
	Token string
	User  models.User
}

func NewAuthService(repo *repository.Repository, jwtManager *auth.JWTManager) *AuthService {
	return &AuthService{
		repo: repo,
		jwt:  jwtManager,
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (LoginResult, error) {
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return LoginResult{}, ErrInvalidCredentials
		}

		return LoginResult{}, err
	}

	if err := auth.CheckPassword(user.PasswordHash, password); err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}

	token, err := s.jwt.Generate(user)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		Token: token,
		User:  user,
	}, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id int64) (models.User, error) {
	return s.repo.GetUserByID(ctx, id)
}

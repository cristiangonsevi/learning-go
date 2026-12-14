package auth

import (
	"context"

	"url_shortener/internal/httputil"

	"github.com/jackc/pgx/v5"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

func (s *Service) Login(ctx context.Context, credentials LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.Login(ctx, credentials)
	if err == pgx.ErrNoRows {
		return nil, &httputil.AppError{
			Code:    401,
			Message: "bad credentials",
			Err:     err,
		}
	}

	if err != nil {
		return nil, err
	}

	if err := comparePassword(credentials.Password, user.Password); err != nil {
		return nil, &httputil.AppError{
			Code:    401,
			Message: "bad credentials",
			Err:     err,
		}
	}
	resp := &LoginResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
	return resp, nil
}

func comparePassword(password, hashedPassword string) error {
	return nil
}

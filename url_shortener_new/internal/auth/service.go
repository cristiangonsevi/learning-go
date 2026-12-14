package auth

import (
	"context"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo}
}

func (s *Service) Login(ctx context.Context, credentials LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.Login(ctx, credentials)
	if err != nil {
		return nil, err
	}
	return user, nil
}

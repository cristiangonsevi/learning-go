package user

import "context"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		repo,
	}
}

func (s *Service) CreateUser(ctx context.Context, user CreateUserRequest) (string, error) {
	resp, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return "", err
	}
	return resp, nil
}

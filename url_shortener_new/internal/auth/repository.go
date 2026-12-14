package auth

import (
	"context"

	"url_shortener/internal/database"
	"url_shortener/internal/user"
)

type Repository struct {
	db database.Storage
}

func NewRepository(db database.Storage) *Repository {
	return &Repository{db}
}

func (s *Repository) Login(ctx context.Context, credentials LoginRequest) (*LoginResponse, error) {
	var user user.User
	row := s.db.Pool.QueryRow(ctx, "SELECT id, name, email, password FROM users WHERE email = $1", credentials.Email)
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}
	resp := &LoginResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
	return resp, nil
}

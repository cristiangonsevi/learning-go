package user

import (
	"context"
	"errors"
	"fmt"

	"url_shortener/internal/database"

	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	db *database.Storage
}

func NewUserRepository(db *database.Storage) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(ctx context.Context, user CreateUserRequest) (string, error) {
	_, err := r.db.Pool.Exec(ctx, "INSERT INTO users (name, email, password) VALUES ($1, $2, $3)", user.Name, user.Email, user.Password)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return "", fmt.Errorf("email already exists")
		}
		return "", err
	}
	return "user created", nil
}

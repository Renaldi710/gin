package repository

import (
	"context"
	"errors"
	"gin-backend/internal/domain"
)

type userRepository struct {
	// Place DB connection (e.g. *gorm.DB) here
}

func NewUserRepository() domain.UserRepository {
	return &userRepository{}
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*domain.User, error) {
	// Dummy logic to simulate database call
	if id == 1 {
		return &domain.User{ID: 1, Name: "John Doe", Email: "john@example.com"}, nil
	}
	return nil, errors.New("user not found")
}

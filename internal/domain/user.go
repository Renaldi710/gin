package domain

import "context"

// User represents the entity
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// UserUsecase is the interface that dictates what the Usecase can do
type UserUsecase interface {
	GetByID(ctx context.Context, id int) (*User, error)
}

// UserRepository is the interface that dictates what the Repository can do
type UserRepository interface {
	GetByID(ctx context.Context, id int) (*User, error)
}

package usecase

import (
	"context"
	"gin-backend/internal/domain"
)

type userUsecase struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(repo domain.UserRepository) domain.UserUsecase {
	return &userUsecase{
		userRepo: repo,
	}
}

func (u *userUsecase) GetByID(ctx context.Context, id int) (*domain.User, error) {
	// Business logic goes here (e.g., validation, calculation)
	return u.userRepo.GetByID(ctx, id)
}

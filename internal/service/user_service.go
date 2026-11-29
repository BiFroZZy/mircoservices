package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"microservices/internal/models"
)

type UserRepository interface {
	AddUser(ctx context.Context, user models.User) (error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User,error)
	DeleteUserByID(ctx context.Context, id uuid.UUID) (error)
}

type UserService struct{
	repo UserRepository
	log zerolog.Logger
}

func NewUserService(repo UserRepository, log zerolog.Logger) *UserService {
	return &UserService{repo: repo, log: log}
}
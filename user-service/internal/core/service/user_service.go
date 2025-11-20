package service

import (
	"context"
	"log"
	"user-service/internal/adapter/repository"
	"user-service/internal/core/domain/entity"
	"user-service/utils/conv"
)

type UserServiceInterface interface {
	// Define methods for user service
	SignIn(ctx context.Context, req entity.UserEntity) (*entity.UserEntity, string, error)
}

type userService struct {
	userRepo repository.UserRepositoryInterface
}

func NewUserService(userRepo repository.UserRepositoryInterface) UserServiceInterface {
	return &userService{
		userRepo: userRepo,
	}
}

func (us *userService) SignIn(ctx context.Context, req entity.UserEntity) (*entity.UserEntity, string, error) {
	user, err := us.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		log.Printf("SignIn: failed to get user by email %s: %v", req.Email, err)
		return nil, "", err
	}

	if checkPass := conv.CheckPasswordHash(req.Password, user.Password); !checkPass {
		log.Printf("SignIn: invalid password for email %s", req.Email)
		return nil, "", nil
	}

	return user, "", nil
}

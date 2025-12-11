package service

import (
	"context"
	"log"
	"user-service/config"
	"user-service/internal/adapter/repository"
	"user-service/internal/core/domain/entity"
	"user-service/utils/conv"
)

type UserServiceInterface interface {
	// Define methods for user service
	SignIn(ctx context.Context, req entity.UserEntity) (*entity.UserEntity, string, error)
}

type userService struct {
	userRepo   repository.UserRepositoryInterface
	cfg        *config.Config
	jwtService JwtServiceInterface
}

func NewUserService(userRepo repository.UserRepositoryInterface, cfg *config.Config, jwjwtService JwtServiceInterface) UserServiceInterface {
	return &userService{
		userRepo:   userRepo,
		cfg:        cfg,
		jwtService: jwjwtService,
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

	token, err := us.jwtService.GenerateToken(user.ID)
	if err != nil {
		log.Printf("SignIn: failed to generate token for user ID %d: %v", user.ID, err)
		return nil, "", err
	}

	return user, token, nil
}

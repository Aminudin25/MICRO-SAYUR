package service

import (
	"context"
	"fmt"
	"log"
	"time"
	"user-service/config"
	"user-service/internal/adapter/message"
	"user-service/internal/adapter/repository"
	"user-service/internal/core/domain/entity"
	"user-service/utils/conv"

	"github.com/google/uuid"
)

type UserServiceInterface interface {
	// Define methods for user service
	SignIn(ctx context.Context, req entity.UserEntity) (*entity.UserEntity, string, error)
	CreateUserAccont(ctx context.Context, req entity.UserEntity) error
}

type userService struct {
	userRepo   repository.UserRepositoryInterface
	cfg        *config.Config
	jwtService JwtServiceInterface
}

// CreateUserAccont implements UserServiceInterface.
func (us *userService) CreateUserAccont(ctx context.Context, req entity.UserEntity) error {
	password, err := conv.HashPassword(req.Password)
	if err != nil {
		log.Printf("CreateUserAccont: failed to hash password: %v", err)
		return err
	}
	req.Password = password
	token := uuid.New().String()
	req.Token = token

	err = us.userRepo.CreateUserAccount(ctx, req)
	if err != nil {
		log.Printf("CreateUserAccont: failed to create user account: %v", err)
		return err
	}

	urlVerification := fmt.Sprintf("localhost:8080/verify?token=%v", req.Token)
	messageparam := fmt.Sprintf("Click the link to verify your account: %v", urlVerification)
	err = message.PublishMessage(req.Email, messageparam, "email_verification")
	if err != nil {
		log.Printf("CreateUserAccont: failed to publish verification message: %v", err)
		return err
	}
	return nil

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

	sessionData := map[string]interface{}{
		"user_id":    user.ID,
		"name":       user.Name,
		"email":      user.Email,
		"logged_in":  true,
		"created_at": time.Now().String(),
		"token":      token,
	}

	redisConn := config.NewRedisClient()
	err = redisConn.HSet(ctx, token, sessionData).Err()
	if err != nil {
		log.Printf("SignIn: failed to set session data in Redis for token %s: %v", token, err)
		return nil, "", err
	}

	return user, token, nil
}

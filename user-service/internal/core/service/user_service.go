package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"
	"user-service/config"
	"user-service/internal/adapter/message"
	"user-service/internal/adapter/repository"
	"user-service/internal/core/domain/entity"
	"user-service/utils"
	"user-service/utils/conv"

	"github.com/google/uuid"
)

type UserServiceInterface interface {
	// Define methods for user service
	SignIn(ctx context.Context, req entity.UserEntity) (*entity.UserEntity, string, error)
	CreateUserAccont(ctx context.Context, req entity.UserEntity) error
	ForgetPassword(ctx context.Context, req entity.UserEntity) (string, error)
	VerifyToken(ctx context.Context, token string) (*entity.UserEntity, error)
	UpdatePasswordByID(ctx context.Context, req entity.UserEntity) error
	GetUserByID(ctx context.Context, userID int64) (*entity.UserEntity, error)
	UpdateDataProfile(ctx context.Context, req entity.UserEntity) error
	GetAllCustomers(ctx context.Context, query entity.QueryStringCustomer) ([]entity.UserEntity, int64, int64, error)
	GetCustomerByID(ctx context.Context, userID int64) (*entity.UserEntity, error)
	CreateCustomerAccount(ctx context.Context, req entity.UserEntity) error
	UpdateCustomerAccount(ctx context.Context, req entity.UserEntity) error
	DeleteCustomerAccount(ctx context.Context, userID int64) error
}

type userService struct {
	userRepo              repository.UserRepositoryInterface
	cfg                   *config.Config
	jwtService            JwtServiceInterface
	verificationTokenRepo repository.VerificationTokenRepositoryInterface
}

// DeleteCustomerAccount implements [UserServiceInterface].
func (us *userService) DeleteCustomerAccount(ctx context.Context, userID int64) error {
	return us.userRepo.DeleteCustomerAccount(ctx, userID)
}

// UpdateCustomerAccount implements [UserServiceInterface].
func (us *userService) UpdateCustomerAccount(ctx context.Context, req entity.UserEntity) error {
	passwordNoEncrypt := ""

	if req.Password != "" {
		passwordNoEncrypt = req.Password
		password, err := conv.HashPassword(req.Password)
		if err != nil {
			log.Printf("[UserService] UpdateCustomerAccount: failed to hash password: %v", err)
			return err
		}
		req.Password = password
	}

	err := us.userRepo.UpdateCustomerAccount(ctx, req)
	if err != nil {
		log.Printf("[UserService] UpdateCustomerAccount: failed to update customer account: %v", err)
		return err
	}

	if passwordNoEncrypt != "" {
		messageparam := fmt.Sprintf("Your account has been updated successfully. Your Email: %s, password is: %s", req.Email, passwordNoEncrypt)
		err = message.PublishMessage(req.Email, messageparam, utils.NOTIF_EMAIL_UPDATE_CUSTOMER)
		if err != nil {
			log.Printf("[UserService] UpdateCustomerAccount: failed to publish account update message: %v", err)
			return err
		}
	}

	return nil
}

// CreateCustomerAccount implements [UserServiceInterface].
func (us *userService) CreateCustomerAccount(ctx context.Context, req entity.UserEntity) error {
	passwordNoEncrypt := req.Password
	password, err := conv.HashPassword(req.Password)
	if err != nil {
		log.Printf("[UserService] CreateCustomerAccount: failed to hash password: %v", err)
		return err
	}

	req.Password = password
	err = us.userRepo.CreateCustomerAccount(ctx, req)
	if err != nil {
		log.Printf("[UserService] CreateCustomerAccount: failed to create customer account: %v", err)
		return err
	}

	messageparam := fmt.Sprintf("Your account has been created successfully. Your Email: %s, password is: %s", req.Email, passwordNoEncrypt)
	err = message.PublishMessage(req.Email, messageparam, utils.NOTIF_EMAIL_CREATE_CUSTOMER)
	if err != nil {
		log.Printf("[UserService] CreateCustomerAccount: failed to publish account creation message: %v", err)
		return err
	}
	return nil
}

// GetCustomerByID implements [UserServiceInterface].
func (us *userService) GetCustomerByID(ctx context.Context, userID int64) (*entity.UserEntity, error) {
	return us.userRepo.GetCustomerByID(ctx, userID)
}

// GetAllCustomers implements [UserServiceInterface].
func (us *userService) GetAllCustomers(ctx context.Context, query entity.QueryStringCustomer) ([]entity.UserEntity, int64, int64, error) {
	return us.userRepo.GetAllCustomers(ctx, query)
}

// UpdateDataProfile implements [UserServiceInterface].
func (us *userService) UpdateDataProfile(ctx context.Context, req entity.UserEntity) error {
	return us.userRepo.UpdateDataProfile(ctx, req)
}

// GetUserByID implements [UserServiceInterface].
func (us *userService) GetUserByID(ctx context.Context, userID int64) (*entity.UserEntity, error) {
	return us.userRepo.GetUserByID(ctx, userID)
}

// UpdatePasswordByID implements UserServiceInterface.
func (us *userService) UpdatePasswordByID(ctx context.Context, req entity.UserEntity) error {
	token, err := us.verificationTokenRepo.GetDataByToken(ctx, req.Token)
	if err != nil {
		log.Printf("[UserService-1] UpdatePassword: %v", err)
		return err
	}

	if token.TokenType != "reset_password" {
		err = errors.New("401")
		log.Printf("[UserService-2] UpdatePassword: %v", err)
		return err
	}

	password, err := conv.HashPassword(req.Password)
	if err != nil {
		log.Printf("[UserService-3] UpdatePassword: %v", err)
		return err
	}

	req.Password = password
	req.ID = token.UserID

	err = us.userRepo.UpdatePasswordByID(ctx, req)
	if err != nil {
		log.Printf("[UserService-4] UpdatePassword: %v", err)
		return err
	}

	return nil

}

// VerifyToken implements [UserServiceInterface].
func (us *userService) VerifyToken(ctx context.Context, token string) (*entity.UserEntity, error) {
	verifyToken, err := us.verificationTokenRepo.GetDataByToken(ctx, token)
	if err != nil {
		log.Printf("UserService: VerifyToken failed: %v", err)
		return nil, err
	}

	user, err := us.userRepo.UpdateUserVerifiedStatus(ctx, verifyToken.UserID)
	if err != nil {
		log.Printf("UserService: VerifyToken failed to update user verified status: %v", err)
		return nil, err
	}

	accessToken, err := us.jwtService.GenerateToken(user.ID)
	if err != nil {
		log.Printf("UserService: VerifyToken failed to generate JWT token: %v", err)
		return nil, err
	}

	sessionData := map[string]interface{}{
		"user_id":    user.ID,
		"name":       user.Name,
		"email":      user.Email,
		"logged_in":  true,
		"created_at": time.Now().Format(time.RFC3339),
		"token":      token,
		"role_name":  user.RoleName,
	}

	// Marshal session data to JSON bytes for Redis storage
	sessionDataBytes, err := json.Marshal(sessionData)
	if err != nil {
		log.Printf("UserService: VerifyToken failed to marshal session data: %v", err)
		return nil, err
	}

	redisConn := config.NewConfig().NewRedisClient()
	err = redisConn.Set(ctx, token, sessionDataBytes, time.Hour*23).Err()
	if err != nil {
		log.Printf("UserService: VerifyToken failed to set session data in Redis: %v", err)
		return nil, err
	}

	user.Token = accessToken
	return user, nil
}

// ForgetPassword implements [UserServiceInterface].
func (us *userService) ForgetPassword(ctx context.Context, req entity.UserEntity) (string, error) {
	user, err := us.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		log.Printf("UserService: ForgetPassword by email not found %s: %v", req.Email, err)
		return "", err
	}

	token := uuid.New().String()
	reqEntity := entity.VerificationTokenEntity{
		UserID:    user.ID,
		Token:     token,
		TokenType: "reset_password",
	}

	err = us.verificationTokenRepo.CreateVerificationToken(ctx, reqEntity)
	if err != nil {
		log.Printf("UserService: ForgetPassword update token failed for user ID %d: %v", user.ID, err)
		return "", err
	}
	urlForgot := fmt.Sprintf("%s?token=%s", us.cfg.App.UrlForgetPassword, token)
	messageparam := fmt.Sprintf("Click the link to reset your password: %s", urlForgot)
	err = message.PublishMessage(req.Email, messageparam, "password_reset")
	if err != nil {
		log.Printf("UserService: ForgetPassword publish message failed for email %s: %v", req.Email, err)
		return "", err
	}
	return token, nil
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

func (us *userService) SignIn(ctx context.Context, req entity.UserEntity) (*entity.UserEntity, string, error) {
	user, err := us.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		log.Printf("SignIn: failed to get user by email %s: %v", req.Email, err)
		return nil, "", err
	}

	if checkPass := conv.CheckPasswordHash(req.Password, user.Password); !checkPass {
		err = errors.New("password is incorrect")
		log.Printf("SignIn: invalid password for email %s", req.Email)
		return nil, "", err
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
		"created_at": time.Now().Format(time.RFC3339),
		"token":      token,
		"role_name":  user.RoleName,
	}

	// Marshal session data to JSON bytes for Redis storage
	sessionDataBytes, err := json.Marshal(sessionData)
	if err != nil {
		log.Printf("SignIn: failed to marshal session data: %v", err)
		return nil, "", err
	}

	redisConn := config.NewConfig().NewRedisClient()
	err = redisConn.Set(ctx, token, sessionDataBytes, time.Hour*23).Err()
	if err != nil {
		log.Printf("SignIn: failed to set session data in Redis for token %s: %v", token, err)
		return nil, "", err
	}

	return user, token, nil
}

func NewUserService(userRepo repository.UserRepositoryInterface, cfg *config.Config, jwtService JwtServiceInterface, verificationTokenRepo repository.VerificationTokenRepositoryInterface) UserServiceInterface {
	return &userService{
		userRepo:              userRepo,
		cfg:                   cfg,
		jwtService:            jwtService,
		verificationTokenRepo: verificationTokenRepo,
	}
}

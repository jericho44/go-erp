package service

import (
	"errors"
	cfg "go-boilerplate/internal/config"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/auth/dto"
	"go-boilerplate/internal/modules/auth/entity"
	"go-boilerplate/internal/modules/auth/repository"

	"gorm.io/gorm"
)

type AuthService interface {
	Register(req dto.RegisterRequest) (*dto.UserResponse, error)
	Login(req dto.LoginRequest) (*dto.LoginResponse, error)
	RefreshToken(req dto.RefreshTokenRequest) (string, string, error)
	GetUserProfile(uuid string) (*dto.UserResponse, error)
	GetUserRoles(userID uint64) ([]string, error)
	GetUserPermissions(userID uint64) ([]string, error)
}

type authService struct {
	repo   repository.AuthRepository
	config *cfg.Config
}

func NewAuthService(repo repository.AuthRepository, config *cfg.Config) AuthService {
	return &authService{repo: repo, config: config}
}

func (s *authService) Register(req dto.RegisterRequest) (*dto.UserResponse, error) {
	// Check if user already exists
	existing, err := s.repo.GetUserByEmail(req.Email)
	if err == nil && existing != nil {
		return nil, apperr.NewBusinessError("Email already registered", apperr.ErrCodeValidation)
	}

	hashedPassword, err := helpers.HashPassword(req.Password)
	if err != nil {
		return nil, apperr.NewInternalError("Failed to hash password", err)
	}

	user := &entity.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		Status:   "active",
	}
	user.UUID = helpers.GenerateUUID() // Generate UUID (Rule 44)

	// In a real monolith development, you'd wrap this in a GORM transaction.
	// For simplicity, we just save here.
	if err := s.repo.CreateUser(user); err != nil {
		return nil, apperr.NewDatabaseError("Failed to register user", err)
	}

	// Try assigning default "user" role if role exists in DB
	if role, err := s.repo.GetRoleByName("user"); err == nil && role != nil {
		_ = s.repo.AssignRole(user.ID, role.ID)
	}

	return &dto.UserResponse{
		UUID:      user.UUID,
		Name:      user.Name,
		Email:     user.Email,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *authService) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewUnauthorizedError("Invalid credentials")
		}
		return nil, apperr.NewDatabaseError("Database failure during login", err)
	}

	if !helpers.CheckPasswordHash(req.Password, user.Password) {
		return nil, apperr.NewUnauthorizedError("Invalid credentials")
	}

	if user.Status != "active" {
		return nil, apperr.NewForbiddenError("User account is inactive")
	}

	// Fetch user roles
	roles, err := s.repo.GetUserRoles(user.ID)
	if err != nil {
		return nil, apperr.NewDatabaseError("Failed to fetch user roles", err)
	}

	// Default to user role if none assigned
	if len(roles) == 0 {
		roles = []string{"user"}
	}

	accessToken, refreshToken, err := helpers.GenerateJWTToken(user.ID, user.UUID, roles, s.config)
	if err != nil {
		return nil, apperr.NewInternalError("Failed to generate token", err)
	}

	return &dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: dto.UserResponse{
			UUID:      user.UUID,
			Name:      user.Name,
			Email:     user.Email,
			Status:    user.Status,
			CreatedAt: user.CreatedAt,
		},
	}, nil
}

func (s *authService) RefreshToken(req dto.RefreshTokenRequest) (string, string, error) {
	claims, err := helpers.ValidateJWTToken(req.RefreshToken, s.config.JWT.Secret)
	if err != nil {
		return "", "", apperr.NewUnauthorizedError("Invalid refresh token")
	}

	tokenType, ok := claims["type"].(string)
	if !ok || tokenType != "refresh" {
		return "", "", apperr.NewUnauthorizedError("Invalid token type")
	}

	userUUID, ok := claims["uuid"].(string)
	if !ok {
		return "", "", apperr.NewUnauthorizedError("Invalid token payload")
	}

	user, err := s.repo.GetUserByUUID(userUUID)
	if err != nil {
		return "", "", apperr.NewUnauthorizedError("User not found")
	}

	roles, err := s.repo.GetUserRoles(user.ID)
	if err != nil {
		return "", "", apperr.NewDatabaseError("Failed to fetch user roles", err)
	}

	if len(roles) == 0 {
		roles = []string{"user"}
	}

	return helpers.GenerateJWTToken(user.ID, user.UUID, roles, s.config)
}

func (s *authService) GetUserProfile(uuid string) (*dto.UserResponse, error) {
	user, err := s.repo.GetUserByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.NewNotFoundError("User profile not found")
		}
		return nil, apperr.NewDatabaseError("Database failure", err)
	}

	return &dto.UserResponse{
		UUID:      user.UUID,
		Name:      user.Name,
		Email:     user.Email,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
	}, nil
}

func (s *authService) GetUserRoles(userID uint64) ([]string, error) {
	return s.repo.GetUserRoles(userID)
}

func (s *authService) GetUserPermissions(userID uint64) ([]string, error) {
	return s.repo.GetUserPermissions(userID)
}

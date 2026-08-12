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

	// User Management & RBAC
	ListUsers(params helpers.PaginationParams) ([]dto.UserDetailResponse, int64, error)
	GetUserDetail(uuid string) (*dto.UserDetailResponse, error)
	UpdateUserStatus(uuid string, status string) error
	AssignRolesToUser(userUUID string, roleUUIDs []string) error
	AssignPermissionsToUser(userUUID string, perms []dto.UserPermissionInputDTO) error
	ListRoles() ([]dto.RoleResponse, error)
	ListPermissions() ([]dto.PermissionResponse, error)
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

func (s *authService) ListUsers(params helpers.PaginationParams) ([]dto.UserDetailResponse, int64, error) {
	users, total, err := s.repo.ListUsers(params)
	if err != nil {
		return nil, 0, err
	}
	res := make([]dto.UserDetailResponse, len(users))
	for i, u := range users {
		roles, _ := s.repo.GetUserRoles(u.ID)
		perms, _ := s.repo.GetUserPermissions(u.ID)
		res[i] = dto.UserDetailResponse{
			UserResponse: dto.UserResponse{
				UUID:      u.UUID,
				Name:      u.Name,
				Email:     u.Email,
				Status:    u.Status,
				CreatedAt: u.CreatedAt,
			},
			Roles:       roles,
			Permissions: perms,
		}
	}
	return res, total, nil
}

func (s *authService) GetUserDetail(uuid string) (*dto.UserDetailResponse, error) {
	user, err := s.repo.GetUserByUUID(uuid)
	if err != nil {
		return nil, apperr.NewNotFoundError("User not found")
	}
	roles, _ := s.repo.GetUserRoles(user.ID)
	perms, _ := s.repo.GetUserPermissions(user.ID)
	return &dto.UserDetailResponse{
		UserResponse: dto.UserResponse{
			UUID:      user.UUID,
			Name:      user.Name,
			Email:     user.Email,
			Status:    user.Status,
			CreatedAt: user.CreatedAt,
		},
		Roles:       roles,
		Permissions: perms,
	}, nil
}

func (s *authService) UpdateUserStatus(uuid string, status string) error {
	user, err := s.repo.GetUserByUUID(uuid)
	if err != nil {
		return apperr.NewNotFoundError("User not found")
	}
	user.Status = status
	return s.repo.UpdateUser(user)
}

func (s *authService) AssignRolesToUser(userUUID string, roleUUIDs []string) error {
	user, err := s.repo.GetUserByUUID(userUUID)
	if err != nil {
		return apperr.NewNotFoundError("User not found")
	}
	var roleIDs []uint64
	for _, rUUID := range roleUUIDs {
		r, err := s.repo.GetRoleByUUID(rUUID)
		if err == nil && r != nil {
			roleIDs = append(roleIDs, r.ID)
		}
	}
	return s.repo.SetUserRoles(user.ID, roleIDs)
}

func (s *authService) AssignPermissionsToUser(userUUID string, perms []dto.UserPermissionInputDTO) error {
	user, err := s.repo.GetUserByUUID(userUUID)
	if err != nil {
		return apperr.NewNotFoundError("User not found")
	}

	allPerms, err := s.repo.ListPermissions()
	if err != nil {
		return err
	}
	permMap := make(map[string]uint64)
	for _, p := range allPerms {
		permMap[p.Name] = p.ID
	}

	var inputs []repository.UserPermInput
	for _, p := range perms {
		if pID, exists := permMap[p.PermissionName]; exists {
			inputs = append(inputs, repository.UserPermInput{
				PermissionID: pID,
				IsAllowed:    p.IsAllowed,
			})
		}
	}
	return s.repo.SetUserPermissions(user.ID, inputs)
}

func (s *authService) ListRoles() ([]dto.RoleResponse, error) {
	roles, err := s.repo.ListRoles()
	if err != nil {
		return nil, err
	}
	res := make([]dto.RoleResponse, len(roles))
	for i, r := range roles {
		perms, _ := s.repo.GetRolePermissions(r.ID)
		res[i] = dto.RoleResponse{
			UUID:        r.UUID,
			Name:        r.Name,
			Description: r.Description,
			Permissions: perms,
		}
	}
	return res, nil
}

func (s *authService) ListPermissions() ([]dto.PermissionResponse, error) {
	perms, err := s.repo.ListPermissions()
	if err != nil {
		return nil, err
	}
	res := make([]dto.PermissionResponse, len(perms))
	for i, p := range perms {
		res[i] = dto.PermissionResponse{
			UUID:        p.UUID,
			Name:        p.Name,
			Description: p.Description,
		}
	}
	return res, nil
}


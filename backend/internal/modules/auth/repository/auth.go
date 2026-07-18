package repository

import (
	"go-boilerplate/internal/modules/auth/entity"

	"gorm.io/gorm"
)

type AuthRepository interface {
	CreateUser(user *entity.User) error
	GetUserByEmail(email string) (*entity.User, error)
	GetUserByUUID(uuid string) (*entity.User, error)
	AssignRole(userID uint64, roleID uint64) error
	GetUserRoles(userID uint64) ([]string, error)
	GetUserPermissions(userID uint64) ([]string, error)
	GetRoleByName(name string) (*entity.Role, error)
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) CreateUser(user *entity.User) error {
	return r.db.Create(user).Error
}

func (r *authRepository) GetUserByEmail(email string) (*entity.User, error) {
	var user entity.User
	if err := r.db.Where("email = ? AND deleted_at IS NULL", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) GetUserByUUID(uuid string) (*entity.User, error) {
	var user entity.User
	if err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) AssignRole(userID uint64, roleID uint64) error {
	userRole := &entity.UserRole{
		UserID: userID,
		RoleID: roleID,
	}
	return r.db.Create(userRole).Error
}

func (r *authRepository) GetRoleByName(name string) (*entity.Role, error) {
	var role entity.Role
	if err := r.db.Where("name = ? AND deleted_at IS NULL", name).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *authRepository) GetUserRoles(userID uint64) ([]string, error) {
	var roles []string
	err := r.db.Model(&entity.Role{}).
		Select("roles.name").
		Joins("join user_roles on user_roles.role_id = roles.id").
		Where("user_roles.user_id = ? AND roles.deleted_at IS NULL AND user_roles.deleted_at IS NULL", userID).
		Pluck("roles.name", &roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *authRepository) GetUserPermissions(userID uint64) ([]string, error) {
	// 1. Get role-based permissions
	var rolePerms []string
	err := r.db.Model(&entity.Permission{}).
		Select("distinct permissions.name").
		Joins("join role_permissions on role_permissions.permission_id = permissions.id").
		Joins("join user_roles on user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ? AND permissions.deleted_at IS NULL AND role_permissions.deleted_at IS NULL AND user_roles.deleted_at IS NULL", userID).
		Pluck("permissions.name", &rolePerms).Error
	if err != nil {
		return nil, err
	}

	// 2. Get direct permissions overrides (is_allowed = true or false)
	var allowedDirect []string
	err = r.db.Model(&entity.Permission{}).
		Select("permissions.name").
		Joins("join user_permissions on user_permissions.permission_id = permissions.id").
		Where("user_permissions.user_id = ? AND user_permissions.is_allowed = ? AND permissions.deleted_at IS NULL AND user_permissions.deleted_at IS NULL", userID, true).
		Pluck("permissions.name", &allowedDirect).Error
	if err != nil {
		return nil, err
	}

	var deniedDirect []string
	err = r.db.Model(&entity.Permission{}).
		Select("permissions.name").
		Joins("join user_permissions on user_permissions.permission_id = permissions.id").
		Where("user_permissions.user_id = ? AND user_permissions.is_allowed = ? AND permissions.deleted_at IS NULL AND user_permissions.deleted_at IS NULL", userID, false).
		Pluck("permissions.name", &deniedDirect).Error
	if err != nil {
		return nil, err
	}

	// 3. Merge: Role permissions + Direct Allowed - Direct Denied
	permMap := make(map[string]bool)
	for _, p := range rolePerms {
		permMap[p] = true
	}
	for _, p := range allowedDirect {
		permMap[p] = true
	}
	for _, p := range deniedDirect {
		delete(permMap, p)
	}

	finalPerms := make([]string, 0, len(permMap))
	for p := range permMap {
		finalPerms = append(finalPerms, p)
	}

	return finalPerms, nil
}

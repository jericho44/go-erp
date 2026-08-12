package repository

import (
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/auth/entity"

	"gorm.io/gorm"
)

type AuthRepository interface {
	CreateUser(user *entity.User) error
	GetUserByEmail(email string) (*entity.User, error)
	GetUserByUUID(uuid string) (*entity.User, error)
	ListUsers(params helpers.PaginationParams) ([]entity.User, int64, error)
	UpdateUser(user *entity.User) error
	AssignRole(userID uint64, roleID uint64) error
	GetUserRoles(userID uint64) ([]string, error)
	GetUserPermissions(userID uint64) ([]string, error)
	GetRoleByName(name string) (*entity.Role, error)
	GetRoleByUUID(uuid string) (*entity.Role, error)
	ListRoles() ([]entity.Role, error)
	ListPermissions() ([]entity.Permission, error)
	SetUserRoles(userID uint64, roleIDs []uint64) error
	SetUserPermissions(userID uint64, perms []UserPermInput) error
	GetRolePermissions(roleID uint64) ([]string, error)
}

type UserPermInput struct {
	PermissionID uint64
	IsAllowed    bool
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

func (r *authRepository) ListUsers(params helpers.PaginationParams) ([]entity.User, int64, error) {
	var users []entity.User
	var total int64
	query := r.db.Model(&entity.User{}).Where("deleted_at IS NULL")
	if params.Search != "" {
		p := "%" + params.Search + "%"
		query = query.Where("name LIKE ? OR email LIKE ?", p, p)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (params.Page - 1) * params.Limit
	err := query.Order("created_at desc").Offset(offset).Limit(params.Limit).Find(&users).Error
	return users, total, err
}

func (r *authRepository) UpdateUser(user *entity.User) error {
	return r.db.Save(user).Error
}

func (r *authRepository) GetRoleByUUID(uuid string) (*entity.Role, error) {
	var role entity.Role
	err := r.db.Where("uuid = ? AND deleted_at IS NULL", uuid).First(&role).Error
	return &role, err
}

func (r *authRepository) ListRoles() ([]entity.Role, error) {
	var roles []entity.Role
	err := r.db.Where("deleted_at IS NULL").Find(&roles).Error
	return roles, err
}

func (r *authRepository) ListPermissions() ([]entity.Permission, error) {
	var perms []entity.Permission
	err := r.db.Where("deleted_at IS NULL").Order("name asc").Find(&perms).Error
	return perms, err
}

func (r *authRepository) SetUserRoles(userID uint64, roleIDs []uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Delete existing user_roles for user
		if err := tx.Where("user_id = ?", userID).Delete(&entity.UserRole{}).Error; err != nil {
			return err
		}
		for _, roleID := range roleIDs {
			ur := &entity.UserRole{
				UserID: userID,
				RoleID: roleID,
			}
			ur.UUID = helpers.GenerateUUID()
			if err := tx.Create(ur).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *authRepository) SetUserPermissions(userID uint64, perms []UserPermInput) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&entity.UserPermission{}).Error; err != nil {
			return err
		}
		for _, p := range perms {
			up := &entity.UserPermission{
				UserID:       userID,
				PermissionID: p.PermissionID,
				IsAllowed:    p.IsAllowed,
			}
			up.UUID = helpers.GenerateUUID()
			if err := tx.Create(up).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *authRepository) GetRolePermissions(roleID uint64) ([]string, error) {
	var perms []string
	err := r.db.Model(&entity.Permission{}).
		Select("permissions.name").
		Joins("join role_permissions on role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ? AND permissions.deleted_at IS NULL", roleID).
		Pluck("permissions.name", &perms).Error
	return perms, err
}


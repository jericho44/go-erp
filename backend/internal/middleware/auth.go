package middleware

import (
	"net/http"
	"strings"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/modules/auth/service"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
)

// AuthRequired validates JWT token and registers user details on the context
func AuthRequired(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "Missing Authorization header", string(apperr.ErrCodeAuth), nil)
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, http.StatusUnauthorized, "Invalid token format, expected 'Bearer <token>'", string(apperr.ErrCodeAuth), nil)
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := helpers.ValidateJWTToken(tokenStr, secret)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "Invalid or expired token", string(apperr.ErrCodeAuth), err.Error())
			c.Abort()
			return
		}

		// Ensure access token is used
		tokenType, ok := claims["type"].(string)
		if !ok || tokenType != "access" {
			response.Error(c, http.StatusUnauthorized, "Invalid token type, expected access token", string(apperr.ErrCodeAuth), nil)
			c.Abort()
			return
		}

		// Extract claims
		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "Invalid user ID claim", string(apperr.ErrCodeAuth), nil)
			c.Abort()
			return
		}

		userUUID, ok := claims["uuid"].(string)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "Invalid UUID claim", string(apperr.ErrCodeAuth), nil)
			c.Abort()
			return
		}

		var roles []string
		if rolesInterface, ok := claims["roles"].([]interface{}); ok {
			for _, r := range rolesInterface {
				if rStr, ok := r.(string); ok {
					roles = append(roles, rStr)
				}
			}
		}

		// Set variables to Gin Context
		c.Set(string(constants.UserIDKey), uint64(userIDFloat))
		c.Set(string(constants.UserUUIDKey), userUUID)
		c.Set(string(constants.UserRolesKey), roles)

		c.Next()
	}
}

// RequireRole enforces role-based access checks (RBAC)
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get(string(constants.UserRolesKey))
		if !exists {
			response.Error(c, http.StatusForbidden, "Access Denied: Missing role information", string(apperr.ErrCodeForbidden), nil)
			c.Abort()
			return
		}

		userRoles, ok := val.([]string)
		if !ok {
			response.Error(c, http.StatusForbidden, "Access Denied: Invalid role context type", string(apperr.ErrCodeForbidden), nil)
			c.Abort()
			return
		}

		// Superadmin bypass (customizable standard)
		for _, ur := range userRoles {
			if ur == "superadmin" {
				c.Next()
				return
			}
		}

		// Check intersection of roles
		for _, ar := range allowedRoles {
			for _, ur := range userRoles {
				if ar == ur {
					c.Next()
					return
				}
			}
		}

		response.Error(c, http.StatusForbidden, "Access Denied: Insufficient roles", string(apperr.ErrCodeForbidden), nil)
		c.Abort()
	}
}

// RequirePermission enforces permission-based access checks (RBAC with direct overrides)
func RequirePermission(authSvc service.AuthService, requiredPermissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		val, exists := c.Get(string(constants.UserIDKey))
		if !exists {
			response.Error(c, http.StatusForbidden, "Access Denied: Missing authentication credentials", string(apperr.ErrCodeForbidden), nil)
			c.Abort()
			return
		}

		userID, ok := val.(uint64)
		if !ok {
			response.Error(c, http.StatusForbidden, "Access Denied: Invalid user ID context", string(apperr.ErrCodeForbidden), nil)
			c.Abort()
			return
		}

		// Perform superadmin check (can skip database calls for permissions if superadmin role exists)
		roleVal, roleExists := c.Get(string(constants.UserRolesKey))
		if roleExists {
			if userRoles, ok := roleVal.([]string); ok {
				for _, ur := range userRoles {
					if ur == "superadmin" {
						c.Next()
						return
					}
				}
			}
		}

		// Fetch permissions dynamically from DB (respects direct overrides and updates instantly)
		userPermissions, err := authSvc.GetUserPermissions(userID)
		if err != nil {
			response.Error(c, http.StatusInternalServerError, "Access Denied: Error retrieving user rights", string(apperr.ErrCodeSystem), err.Error())
			c.Abort()
			return
		}

		// Check intersections
		for _, rp := range requiredPermissions {
			for _, up := range userPermissions {
				if rp == up {
					c.Next()
					return
				}
			}
		}

		response.Error(c, http.StatusForbidden, "Access Denied: Insufficient permissions", string(apperr.ErrCodeForbidden), nil)
		c.Abort()
	}
}

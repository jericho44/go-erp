package helpers

import (
	"strconv"
	"time"

	cfg "go-boilerplate/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// GenerateUUID generates a random UUID string.
func GenerateUUID() string {
	return uuid.New().String()
}

// HashPassword generates a bcrypt hash of a password.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares a raw password against a hash.
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// JWTClaims holds specific JWT payloads
type JWTClaims struct {
	UserID uint     `json:"user_id"`
	UUID   string   `json:"uuid"`
	Roles  []string `json:"roles"`
	jwt.MapClaims
}

// GenerateJWTToken creates access and refresh tokens
func GenerateJWTToken(userID uint64, userUUID string, roles []string, c *cfg.Config) (string, string, error) {
	// Access Token
	accessClaims := jwt.MapClaims{
		"user_id": userID,
		"uuid":    userUUID,
		"roles":   roles,
		"exp":     time.Now().Add(time.Hour * time.Duration(c.JWT.AccessExpirationHours)).Unix(),
		"iat":     time.Now().Unix(),
		"type":    "access",
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessStr, err := accessToken.SignedString([]byte(c.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	// Refresh Token
	refreshClaims := jwt.MapClaims{
		"user_id": userID,
		"uuid":    userUUID,
		"exp":     time.Now().Add(time.Hour * 24 * time.Duration(c.JWT.RefreshExpirationDays)).Unix(),
		"iat":     time.Now().Unix(),
		"type":    "refresh",
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshStr, err := refreshToken.SignedString([]byte(c.JWT.Secret))
	if err != nil {
		return "", "", err
	}

	return accessStr, refreshStr, nil
}

// ValidateJWTToken parses and validates a JWT token string
func ValidateJWTToken(tokenStr string, secret string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}

// PaginationParams represents standard request query inputs
type PaginationParams struct {
	Page    int
	Limit   int
	Search  string
	Sort    string
	Order   string
	Status  string
}

// GetPaginationParams extracts paging params from query strings (Rule 122)
func GetPaginationParams(c *gin.Context) PaginationParams {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("per_page", "10"))
	if err != nil || limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100 // Rule 114: Max pagination size 100
	}

	search := c.Query("search")
	sort := c.DefaultQuery("sort", "created_at")   // Rule 123
	order := c.DefaultQuery("order", "desc")       // Rule 123
	status := c.Query("status")

	return PaginationParams{
		Page:    page,
		Limit:   limit,
		Search:  search,
		Sort:    sort,
		Order:   order,
		Status:  status,
	}
}

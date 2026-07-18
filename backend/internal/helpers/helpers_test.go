package helpers

import (
	"testing"

	cfg "go-boilerplate/internal/config"

	"github.com/stretchr/testify/assert"
)

func TestHashPasswordAndCheck(t *testing.T) {
	password := "SecretPassword123"

	// Test hashing
	hash, err := HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, password, hash)

	// Test correct check
	isValid := CheckPasswordHash(password, hash)
	assert.True(t, isValid)

	// Test incorrect check
	isInvalid := CheckPasswordHash("WrongPassword", hash)
	assert.False(t, isInvalid)
}

func TestGenerateUUID(t *testing.T) {
	uuid1 := GenerateUUID()
	uuid2 := GenerateUUID()

	assert.NotEmpty(t, uuid1)
	assert.NotEmpty(t, uuid2)
	assert.NotEqual(t, uuid1, uuid2)
	assert.Len(t, uuid1, 36)
}

func TestJWTTokenGenerationAndValidation(t *testing.T) {
	config := &cfg.Config{
		JWT: cfg.JWTConfig{
			Secret:                "test-secret-key-12345",
			AccessExpirationHours: 1,
			RefreshExpirationDays: 1,
		},
	}

	userID := uint64(42)
	userUUID := "4e782ea2-db97-4ebc-b391-5365e6ea4d40"
	roles := []string{"admin", "user"}

	// Generate
	accessToken, refreshToken, err := GenerateJWTToken(userID, userUUID, roles, config)
	assert.NoError(t, err)
	assert.NotEmpty(t, accessToken)
	assert.NotEmpty(t, refreshToken)

	// Validate Access Token
	accessClaims, err := ValidateJWTToken(accessToken, config.JWT.Secret)
	assert.NoError(t, err)
	assert.Equal(t, float64(userID), accessClaims["user_id"])
	assert.Equal(t, userUUID, accessClaims["uuid"])
	assert.Equal(t, "access", accessClaims["type"])

	rolesInterface := accessClaims["roles"].([]interface{})
	assert.Len(t, rolesInterface, 2)
	assert.Equal(t, "admin", rolesInterface[0])
	assert.Equal(t, "user", rolesInterface[1])

	// Validate Refresh Token
	refreshClaims, err := ValidateJWTToken(refreshToken, config.JWT.Secret)
	assert.NoError(t, err)
	assert.Equal(t, float64(userID), refreshClaims["user_id"])
	assert.Equal(t, userUUID, refreshClaims["uuid"])
	assert.Equal(t, "refresh", refreshClaims["type"])
	assert.Nil(t, refreshClaims["roles"])
}

package security_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/viardex/viardex-go-libs/security"
)

func TestHashPassword_Argon2(t *testing.T) {
	password := "CorrectHorseBatteryStaple123!"

	hash, err := security.HashPassword(password)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)

	assert.True(t, security.CheckPasswordHash(password, hash))
	assert.False(t, security.CheckPasswordHash("WrongPassword", hash))

	assert.True(t, security.VerifyPassword(password, hash))
	assert.False(t, security.VerifyPassword("WrongPassword", hash))
}

func TestHashPassword_Bcrypt(t *testing.T) {
	password := "BcryptSecurePass456$"

	hash, err := security.HashPasswordBcrypt(password, 10)
	require.NoError(t, err)
	assert.NotEmpty(t, hash)

	assert.True(t, security.CheckPasswordBcrypt(password, hash))
	assert.False(t, security.CheckPasswordBcrypt("WrongPass", hash))

	assert.True(t, security.VerifyPassword(password, hash))
	assert.False(t, security.VerifyPassword("WrongPass", hash))
}

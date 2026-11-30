package jwt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tokenjwt "github.com/viardex/viardex-go-libs/jwt"
)

func TestSignerAndVerifier_SignAndParseHMAC(t *testing.T) {
	secret := "super-secret-key-for-fintech-app"
	config := tokenjwt.Config{Algorithm: "HS256", Issuer: "viardex-test", Audience: "test-app", PrivateKey: secret}
	signer, err := tokenjwt.NewSigner(config)
	require.NoError(t, err)

	config.PublicKey = secret
	verifier, err := tokenjwt.NewVerifier(config)
	require.NoError(t, err)

	now := time.Now()
	claims := tokenjwt.NewClaims("user-12345", "viardex-test", "test-app", "token-id", now, now, now.Add(time.Hour))
	claims = tokenjwt.Claims{
		RegisteredClaims: claims.RegisteredClaims,
		Email:            "user@viardex.com",
		Role:             "customer",
	}
	tokenStr, err := signer.Sign(claims)
	require.NoError(t, err)
	assert.NotEmpty(t, tokenStr)

	parsed, err := verifier.Verify(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, "user-12345", parsed.Subject)
	assert.Equal(t, "user@viardex.com", parsed.Email)
}

func TestNewRejectsMissingHMACKey(t *testing.T) {
	_, _, err := tokenjwt.New(tokenjwt.Config{Algorithm: "HS256"})
	require.ErrorIs(t, err, tokenjwt.ErrSigningKeyMissing)
}

package jwtauth_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/viardex/viardex-go-libs/jwtauth"
)

func TestSignerAndVerifier_SignAndParseHMAC(t *testing.T) {
	secret := "super-secret-key-for-fintech-app"
	config := jwtauth.Config{Algorithm: "HS256", Issuer: "viardex-test", Audience: "test-app", PrivateKey: secret}
	signer, err := jwtauth.NewSigner(config)
	require.NoError(t, err)

	config.PublicKey = secret
	verifier, err := jwtauth.NewVerifier(config)
	require.NoError(t, err)

	now := time.Now()
	claims := jwtauth.NewClaims("user-12345", "viardex-test", "test-app", "token-id", now, now, now.Add(time.Hour))
	claims = jwtauth.Claims{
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
	_, _, err := jwtauth.New(jwtauth.Config{Algorithm: "HS256"})
	require.ErrorIs(t, err, jwtauth.ErrSigningKeyMissing)
}

func TestSignerAndVerifier_ES256AndStrictIssuerAudience(t *testing.T) {
	signer, verifier, err := jwtauth.New(jwtauth.Config{
		Algorithm: "ES256",
		Issuer:    "viardex-auth",
		Audience:  "viardex-mobile",
	})
	require.NoError(t, err)

	now := time.Now()
	claims := jwtauth.NewClaims("user-es-1", "viardex-auth", "viardex-mobile", "jti-1", now, now, now.Add(time.Hour))
	tok, err := signer.Sign(claims)
	require.NoError(t, err)

	parsed, err := verifier.Verify(tok)
	require.NoError(t, err)
	require.Equal(t, "user-es-1", parsed.Subject)

	noIssVerifier, err := jwtauth.NewVerifier(jwtauth.Config{
		Algorithm: "ES256",
		Audience:  "viardex-mobile",
	})
	require.NoError(t, err)
	_, err = noIssVerifier.Verify(tok)
	require.ErrorIs(t, err, jwtauth.ErrMissingIssuer)

	noAudVerifier, err := jwtauth.NewVerifier(jwtauth.Config{
		Algorithm: "ES256",
		Issuer:    "viardex-auth",
	})
	require.NoError(t, err)
	_, err = noAudVerifier.Verify(tok)
	require.ErrorIs(t, err, jwtauth.ErrMissingAudience)
}

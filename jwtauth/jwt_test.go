package jwtauth_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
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
		DeviceID:         "device-1",
	}
	tokenStr, err := signer.Sign(claims)
	require.NoError(t, err)
	assert.NotEmpty(t, tokenStr)

	parsed, err := verifier.Verify(tokenStr)
	require.NoError(t, err)
	assert.Equal(t, "user-12345", parsed.Subject)
	assert.Equal(t, "user@viardex.com", parsed.Email)
	assert.Equal(t, "device-1", parsed.DeviceID)
}

func TestNewRejectsMissingHMACKey(t *testing.T) {
	_, _, err := jwtauth.New(jwtauth.Config{Algorithm: "HS256"})
	require.ErrorIs(t, err, jwtauth.ErrSigningKeyMissing)
}

func generateECDSAPEM(t *testing.T, curve elliptic.Curve) (privPEM, pubPEM string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(curve, rand.Reader)
	require.NoError(t, err)
	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	require.NoError(t, err)
	privPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER}))
	pubPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))
	return privPEM, pubPEM
}

func TestSignerAndVerifier_ES256AndStrictIssuerAudience(t *testing.T) {
	privPEM, pubPEM := generateECDSAPEM(t, elliptic.P256())
	signer, verifier, err := jwtauth.New(jwtauth.Config{
		Algorithm:  "ES256",
		Issuer:     "viardex-auth",
		Audience:   "viardex-mobile",
		PrivateKey: privPEM,
		PublicKey:  pubPEM,
	})
	require.NoError(t, err)

	now := time.Now()
	claims := jwtauth.NewClaims("user-es-1", "viardex-auth", "viardex-mobile", "jti-1", now, now, now.Add(time.Hour))
	tok, err := signer.Sign(claims)
	require.NoError(t, err)

	parsed, err := verifier.Verify(tok)
	require.NoError(t, err)
	require.Equal(t, "user-es-1", parsed.Subject)

	wrongIssVerifier, err := jwtauth.NewVerifier(jwtauth.Config{
		Algorithm: "ES256",
		Issuer:    "other-issuer",
		Audience:  "viardex-mobile",
		PublicKey: pubPEM,
	})
	require.NoError(t, err)
	_, err = wrongIssVerifier.Verify(tok)
	require.Error(t, err)

	wrongAudVerifier, err := jwtauth.NewVerifier(jwtauth.Config{
		Algorithm: "ES256",
		Issuer:    "viardex-auth",
		Audience:  "other-aud",
		PublicKey: pubPEM,
	})
	require.NoError(t, err)
	_, err = wrongAudVerifier.Verify(tok)
	require.Error(t, err)

	blankAllowedAudVerifier, err := jwtauth.NewVerifier(jwtauth.Config{
		Algorithm:        "ES256",
		Issuer:           "viardex-auth",
		AllowedAudiences: []string{"", "   "},
		PublicKey:        pubPEM,
	})
	require.NoError(t, err)
	_, err = blankAllowedAudVerifier.Verify(tok)
	require.ErrorIs(t, err, jwtauth.ErrMissingAudience)

	noIssVerifier, err := jwtauth.NewVerifier(jwtauth.Config{
		Algorithm: "ES256",
		Audience:  "viardex-mobile",
		PublicKey: pubPEM,
	})
	require.NoError(t, err)
	_, err = noIssVerifier.Verify(tok)
	require.ErrorIs(t, err, jwtauth.ErrMissingIssuer)

	noAudVerifier, err := jwtauth.NewVerifier(jwtauth.Config{
		Algorithm: "ES256",
		Issuer:    "viardex-auth",
		PublicKey: pubPEM,
	})
	require.NoError(t, err)
	_, err = noAudVerifier.Verify(tok)
	require.ErrorIs(t, err, jwtauth.ErrMissingAudience)

	p384Priv, p384Pub := generateECDSAPEM(t, elliptic.P384())
	_, _, err = jwtauth.New(jwtauth.Config{
		Algorithm:  "ES256",
		PrivateKey: p384Priv,
		PublicKey:  p384Pub,
	})
	require.ErrorIs(t, err, jwtauth.ErrUnsupportedAlgorithm)
}

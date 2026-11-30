package jwtauth

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type Signer struct {
	key    any
	method jwt.SigningMethod
}

func NewSigner(config Config) (*Signer, error) {
	signer, _, err := New(config)
	return signer, err
}

func (s *Signer) Sign(claims Claims) (string, error) {
	if s == nil || s.key == nil {
		return "", ErrSigningKeyMissing
	}
	token := jwt.NewWithClaims(s.method, claims)
	return token.SignedString(s.key)
}

func resolveSigningMethod(algorithm string) (jwt.SigningMethod, error) {
	switch strings.ToUpper(algorithm) {
	case "RS256":
		return jwt.SigningMethodRS256, nil
	case "RS384":
		return jwt.SigningMethodRS384, nil
	case "RS512":
		return jwt.SigningMethodRS512, nil
	case "ES256":
		return jwt.SigningMethodES256, nil
	case "ES384":
		return jwt.SigningMethodES384, nil
	case "ES512":
		return jwt.SigningMethodES512, nil
	case "HS256":
		return jwt.SigningMethodHS256, nil
	case "HS384":
		return jwt.SigningMethodHS384, nil
	case "HS512":
		return jwt.SigningMethodHS512, nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedAlgorithm, algorithm)
	}
}

func resolveKeys(config Config, algorithm string) (publicKey, privateKey any, err error) {
	if strings.HasPrefix(algorithm, "HS") {
		if config.PrivateKey != "" && config.PublicKey != "" && config.PrivateKey != config.PublicKey {
			return nil, nil, errors.New("JWT HMAC keys do not match")
		}
		secret := config.PrivateKey
		if secret == "" {
			secret = config.PublicKey
		}
		if secret == "" {
			return nil, nil, ErrSigningKeyMissing
		}
		key := []byte(secret)
		return key, key, nil
	}

	privatePEM := normalizeMultiline(config.PrivateKey)
	publicPEM := normalizeMultiline(config.PublicKey)
	if privatePEM != "" {
		privateKey, err = parsePrivateKey(privatePEM)
		if err != nil {
			return nil, nil, fmt.Errorf("parse JWT private key: %w", err)
		}
		switch key := privateKey.(type) {
		case *rsa.PrivateKey:
			publicKey = &key.PublicKey
		case *ecdsa.PrivateKey:
			publicKey = &key.PublicKey
		}
	}
	if publicPEM != "" {
		parsed, parseErr := parsePublicKey(publicPEM)
		if parseErr != nil {
			return nil, nil, fmt.Errorf("parse JWT public key: %w", parseErr)
		}
		if parsed != nil {
			if privateKey != nil && !publicKeysMatch(publicKey, parsed) {
				return nil, nil, errors.New("JWT public and private keys do not match")
			}
			publicKey = parsed
		}
	}
	if privateKey == nil && publicKey == nil {
		privateKey, publicKey, err = generateEphemeralRSAKey()
		if err != nil {
			return nil, nil, fmt.Errorf("generate ephemeral JWT key: %w", err)
		}
	}
	return publicKey, privateKey, nil
}

func publicKeysMatch(first, second any) bool {
	firstDER, err := x509.MarshalPKIXPublicKey(first)
	if err != nil {
		return false
	}
	secondDER, err := x509.MarshalPKIXPublicKey(second)
	if err != nil {
		return false
	}
	return bytes.Equal(firstDER, secondDER)
}

func normalizeMultiline(value string) string {
	return strings.ReplaceAll(value, `\n`, "\n")
}

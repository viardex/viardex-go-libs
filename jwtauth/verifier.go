package jwtauth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type Verifier struct {
	key    any
	config Config
}

func New(config Config) (*Signer, *Verifier, error) {
	algorithm := strings.ToUpper(strings.TrimSpace(config.Algorithm))
	if algorithm == "" {
		algorithm = "RS256"
	}
	method, err := resolveSigningMethod(algorithm)
	if err != nil {
		return nil, nil, err
	}
	publicKey, privateKey, err := resolveKeys(config, algorithm)
	if err != nil {
		return nil, nil, err
	}
	config.Algorithm = algorithm
	config.PrivateKey = normalizeMultiline(config.PrivateKey)
	config.PublicKey = normalizeMultiline(config.PublicKey)
	config.AllowedAudiences = normalizeAudiences(config.AllowedAudiences)
	return &Signer{key: privateKey, method: method}, &Verifier{key: publicKey, config: config}, nil
}

func NewVerifier(config Config) (*Verifier, error) {
	_, verifier, err := New(config)
	return verifier, err
}

func (v *Verifier) Verify(raw string) (Claims, error) {
	if v == nil || v.key == nil {
		return Claims{}, ErrVerificationKeyMissing
	}
	if strings.TrimSpace(v.config.Issuer) == "" {
		return Claims{}, ErrMissingIssuer
	}
	allowedAudiences := normalizeAudiences(v.config.AllowedAudiences)
	if strings.TrimSpace(v.config.Audience) == "" && len(allowedAudiences) == 0 {
		return Claims{}, ErrMissingAudience
	}
	claims := Claims{}
	options := []jwt.ParserOption{jwt.WithIssuer(v.config.Issuer)}
	if len(allowedAudiences) == 0 {
		options = append(options, jwt.WithAudience(v.config.Audience))
	}
	token, err := jwt.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
		if token.Method.Alg() != v.config.Algorithm {
			return nil, fmt.Errorf("%w: %s", ErrUnexpectedAlgorithm, token.Header["alg"])
		}
		return v.key, nil
	}, options...)
	if err != nil {
		return Claims{}, err
	}
	if !token.Valid {
		return Claims{}, ErrInvalidToken
	}
	if claims.Subject == "" {
		return Claims{}, ErrMissingSubject
	}
	if claims.Issuer == "" {
		return Claims{}, ErrMissingIssuer
	}
	if len(claims.Audience) == 0 {
		return Claims{}, ErrMissingAudience
	}
	if len(allowedAudiences) > 0 && !matchAudience(claims.Audience, allowedAudiences) {
		return Claims{}, ErrAudienceNotAllowed
	}
	return claims, nil
}

func normalizeAudiences(audiences []string) []string {
	if len(audiences) == 0 {
		return nil
	}
	normalized := make([]string, 0, len(audiences))
	for _, aud := range audiences {
		if trimmed := strings.TrimSpace(aud); trimmed != "" {
			normalized = append(normalized, trimmed)
		}
	}
	return normalized
}

func matchAudience(actual, allowed []string) bool {
	for _, expected := range allowed {
		expected = strings.TrimSpace(expected)
		if expected == "" {
			continue
		}
		for _, audience := range actual {
			if strings.TrimSpace(audience) == expected {
				return true
			}
		}
	}
	return false
}

func parsePublicKey(publicKey string) (any, error) {
	if strings.TrimSpace(publicKey) == "" {
		return nil, errors.New("missing JWT public key configuration")
	}
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		return nil, errors.New("invalid JWT public key format")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	switch key := parsed.(type) {
	case *rsa.PublicKey, *ecdsa.PublicKey:
		return key, nil
	default:
		return nil, errors.New("unsupported JWT public key type")
	}
}

func parsePrivateKey(privateKey string) (any, error) {
	if strings.TrimSpace(privateKey) == "" {
		return nil, errors.New("missing JWT private key configuration")
	}
	block, _ := pem.Decode([]byte(privateKey))
	if block == nil {
		return nil, errors.New("invalid JWT private key format: not PEM encoded")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		switch key := key.(type) {
		case *rsa.PrivateKey, *ecdsa.PrivateKey:
			return key, nil
		default:
			return nil, errors.New("unsupported PKCS#8 private key type")
		}
	}
	return nil, errors.New("failed to parse private key")
}

func generateEphemeralRSAKey() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, err
	}
	return privateKey, &privateKey.PublicKey, nil
}

func generateEphemeralECDSAKey(algorithm string) (*ecdsa.PrivateKey, *ecdsa.PublicKey, error) {
	var curve elliptic.Curve
	switch strings.ToUpper(algorithm) {
	case "ES256":
		curve = elliptic.P256()
	case "ES384":
		curve = elliptic.P384()
	case "ES512":
		curve = elliptic.P521()
	default:
		return nil, nil, fmt.Errorf("%w: %s", ErrUnsupportedAlgorithm, algorithm)
	}
	privateKey, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	return privateKey, &privateKey.PublicKey, nil
}

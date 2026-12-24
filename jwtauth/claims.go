// Package jwtauth implements JWT claims, signing, and verification for RSA, ECDSA, and HMAC keys.
package jwtauth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwt.RegisteredClaims
	TokenType   string   `json:"token_type,omitempty"`
	Role        string   `json:"role,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Scope       string   `json:"scope,omitempty"`
	Email       string   `json:"email,omitempty"`
	DeviceID    string   `json:"device_id,omitempty"`
}

func NewClaims(subject, issuer, audience, id string, issuedAt, notBefore, expiresAt time.Time) Claims {
	return Claims{
		Subject:   subject,
		Issuer:    issuer,
		Audience:  jwt.ClaimStrings{audience},
		ID:        id,
		IssuedAt:  jwt.NewNumericDate(issuedAt),
		NotBefore: jwt.NewNumericDate(notBefore),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
}

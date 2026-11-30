package jwtauth

import "time"

type Config struct {
	Algorithm        string
	Issuer           string
	Audience         string
	AllowedAudiences []string
	PublicKey        string
	PrivateKey       string
	AccessTokenTTL   time.Duration
	RefreshTokenTTL  time.Duration
}

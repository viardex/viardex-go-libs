package jwtauth

import "errors"

var (
	ErrSigningKeyMissing      = errors.New("JWT signing key is not configured")
	ErrVerificationKeyMissing = errors.New("JWT verification key is not configured")
	ErrInvalidToken           = errors.New("JWT is invalid")
	ErrUnsupportedAlgorithm   = errors.New("unsupported JWT signing algorithm")
	ErrUnexpectedAlgorithm    = errors.New("unexpected JWT signing algorithm")
	ErrMissingSubject         = errors.New("JWT payload is missing required sub claim")
	ErrMissingIssuer          = errors.New("JWT payload is missing required iss claim")
	ErrMissingAudience        = errors.New("JWT payload is missing required aud claim")
	ErrAudienceNotAllowed     = errors.New("JWT audience is not in allowed audiences list")
)

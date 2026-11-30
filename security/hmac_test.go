package security_test

import (
	"crypto/sha512"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/viardex/viardex-go-libs/security"
)

func TestHMACSHA256(t *testing.T) {
	secret := []byte("webhook-signing-secret")
	payload := []byte(`{"event":"transfer.completed","amount":5000}`)

	rawDigest := security.ComputeHMACSHA256Bytes(payload, secret)
	assert.Len(t, rawDigest, 32)

	signature := security.ComputeHMACSHA256(payload, secret)
	assert.NotEmpty(t, signature)
	assert.Equal(t, hex.EncodeToString(rawDigest), signature)

	assert.True(t, security.VerifyHMACSHA256(payload, signature, secret))
	assert.True(t, security.VerifyHMACSHA256(payload, "  "+signature+"  ", secret))
	assert.False(t, security.VerifyHMACSHA256([]byte(`{"tampered":true}`), signature, secret))
	assert.False(t, security.VerifyHMACSHA256(payload, signature, []byte("wrong-secret")))
}

func TestVerifyHMACHex_SHA512(t *testing.T) {
	secret := []byte("safehaven-secret")
	payload := []byte(`{"event":"transfer.completed"}`)

	signature := security.ComputeHMACHex(sha512.New, payload, secret)
	assert.True(t, security.VerifyHMACHex(sha512.New, payload, signature, secret))
	assert.False(t, security.VerifyHMACHex(sha512.New, []byte(`{"event":"transfer.failed"}`), signature, secret))
}

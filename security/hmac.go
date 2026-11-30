package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"hash"
	"strings"
)

func ComputeHMACSHA256Bytes(data, secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}

func ComputeHMACSHA256(data, secret []byte) string {
	return hex.EncodeToString(ComputeHMACSHA256Bytes(data, secret))
}

func VerifyHMACSHA256(data []byte, signatureHex string, secret []byte) bool {
	return VerifyHMACHex(sha256.New, data, signatureHex, secret)
}

func ComputeHMACHex(hashFn func() hash.Hash, data, secret []byte) string {
	mac := hmac.New(hashFn, secret)
	_, _ = mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}

func VerifyHMACHex(hashFn func() hash.Hash, data []byte, signatureHex string, secret []byte) bool {
	expected := ComputeHMACHex(hashFn, data, secret)
	actual := strings.ToLower(strings.TrimSpace(signatureHex))
	return subtle.ConstantTimeCompare([]byte(actual), []byte(expected)) == 1
}

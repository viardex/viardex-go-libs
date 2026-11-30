package security

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

const recoveryCodeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// GenerateRecoveryCodes returns count plaintext XXXX-XXXX-XXXX-XXXX codes and their SHA-256 hex digests.
func GenerateRecoveryCodes(count int) ([]string, []string, error) {
	if count <= 0 {
		count = 8
	}
	plain := make([]string, 0, count)
	hashes := make([]string, 0, count)
	max := big.NewInt(int64(len(recoveryCodeAlphabet)))

	for range count {
		buf := make([]byte, 16)
		for i := range buf {
			n, err := rand.Int(rand.Reader, max)
			if err != nil {
				return nil, nil, fmt.Errorf("generate recovery code: %w", err)
			}
			buf[i] = recoveryCodeAlphabet[n.Int64()]
		}
		code := fmt.Sprintf("%s-%s-%s-%s", string(buf[:4]), string(buf[4:8]), string(buf[8:12]), string(buf[12:]))
		plain = append(plain, code)
		hashes = append(hashes, hashRecoveryCode(code))
	}
	return plain, hashes, nil
}

// VerifyAndConsumeRecoveryCode checks code against stored SHA-256 hashes using constant-time comparison
// and returns whether it matched along with the remaining unused hashes.
func VerifyAndConsumeRecoveryCode(code string, hashes []string) (bool, []string) {
	candidate := hashRecoveryCode(code)
	if candidate == "" || len(hashes) == 0 {
		return false, hashes
	}

	matchedIdx := -1
	for i, h := range hashes {
		if len(h) == len(candidate) && subtle.ConstantTimeCompare([]byte(h), []byte(candidate)) == 1 {
			matchedIdx = i
			break
		}
	}
	if matchedIdx < 0 {
		return false, hashes
	}

	remaining := make([]string, 0, len(hashes)-1)
	remaining = append(remaining, hashes[:matchedIdx]...)
	remaining = append(remaining, hashes[matchedIdx+1:]...)
	return true, remaining
}

func normalizeRecoveryCode(code string) string {
	cleaned := strings.ToUpper(strings.TrimSpace(code))
	return strings.ReplaceAll(cleaned, "-", "")
}

func hashRecoveryCode(code string) string {
	norm := normalizeRecoveryCode(code)
	if norm == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}

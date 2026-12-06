// Package security provides AES-GCM encryption, Argon2/bcrypt password hashing, HMAC helpers, and recovery codes.
package security

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	saltedHeader         = []byte("Salted__")
	ErrInvalidCiphertext = errors.New("invalid ciphertext")
	ErrPadding           = errors.New("invalid pkcs7 padding")
)

const (
	version1Prefix = "v1:"
	gcmNonceSize   = 12
)

// Encrypt encrypts plaintext using authenticated AES-256-GCM with key versioning prefix v1:.
func Encrypt(plaintext, passphrase string) (string, error) {
	key := deriveKey(passphrase)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}

	nonce := make([]byte, gcmNonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return version1Prefix + base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts authenticated v1: (AES-256-GCM) ciphertext.
func Decrypt(encrypted, passphrase string) (string, error) {
	if !strings.HasPrefix(encrypted, version1Prefix) {
		return "", ErrInvalidCiphertext
	}
	raw := strings.TrimPrefix(encrypted, version1Prefix)
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", fmt.Errorf("base64 decode: %w", err)
	}
	if len(data) < gcmNonceSize {
		return "", ErrInvalidCiphertext
	}

	key := deriveKey(passphrase)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create gcm: %w", err)
	}

	nonce := data[:gcmNonceSize]
	ciphertext := data[gcmNonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt authenticated payload: %w", err)
	}
	return string(plaintext), nil
}

// DecryptWithLegacyFallback explicitly permits decrypting legacy CBC payloads for offline migration flows.
func DecryptWithLegacyFallback(encrypted, passphrase string) (string, error) {
	if strings.HasPrefix(encrypted, version1Prefix) {
		return Decrypt(encrypted, passphrase)
	}
	return DecryptLegacyCBC(encrypted, passphrase)
}

// DecryptWithFallback tries primaryPassphrase and fallbackPassphrases using strict v1: AES-256-GCM decryption only.
// For unauthenticated legacy OpenSSL CBC payloads, use DecryptWithLegacyKeyFallback.
func DecryptWithFallback(encrypted, primaryPassphrase string, fallbackPassphrases ...string) (string, error) {
	return decryptWithPassphrases(Decrypt, encrypted, primaryPassphrase, fallbackPassphrases...)
}

// DecryptWithLegacyKeyFallback explicitly permits multi-passphrase decryption of both v1: and legacy CBC payloads during key rotation migrations.
func DecryptWithLegacyKeyFallback(encrypted, primaryPassphrase string, fallbackPassphrases ...string) (string, error) {
	return decryptWithPassphrases(DecryptWithLegacyFallback, encrypted, primaryPassphrase, fallbackPassphrases...)
}

func decryptWithPassphrases(
	decryptFn func(encrypted, passphrase string) (string, error),
	encrypted, primaryPassphrase string,
	fallbackPassphrases ...string,
) (string, error) {
	plaintext, err := decryptFn(encrypted, primaryPassphrase)
	if err == nil {
		return plaintext, nil
	}
	for _, fallback := range fallbackPassphrases {
		if strings.TrimSpace(fallback) == "" {
			continue
		}
		if plaintext, fbErr := decryptFn(encrypted, fallback); fbErr == nil {
			return plaintext, nil
		}
	}
	return "", err
}

func RotateCiphertext(encrypted, oldPassphrase, newPassphrase string) (string, error) {
	plaintext, err := DecryptWithLegacyFallback(encrypted, oldPassphrase)
	if err != nil {
		return "", fmt.Errorf("decrypt ciphertext for rotation: %w", err)
	}
	return Encrypt(plaintext, newPassphrase)
}

// EncryptLegacyCBC provides backwards-compatible OpenSSL EVP AES-256-CBC encryption for external providers like Bridgecard.
func EncryptLegacyCBC(plaintext, passphrase string) (string, error) {
	salt := make([]byte, 8)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	key, iv := evpBytesToKey([]byte(passphrase), salt, 32, 16)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	padded := pkcs7Pad([]byte(plaintext), aes.BlockSize)
	encrypted := make([]byte, len(padded))

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(encrypted, padded)

	out := append(saltedHeader, salt...)
	out = append(out, encrypted...)

	return base64.StdEncoding.EncodeToString(out), nil
}

func DecryptLegacyCBC(encryptedBase64, passphrase string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", fmt.Errorf("base64 decode: %w", err)
	}

	if len(data) < 16 || !bytes.Equal(data[:8], saltedHeader) {
		return "", ErrInvalidCiphertext
	}

	salt := data[8:16]
	ciphertext := data[16:]

	if len(ciphertext)%aes.BlockSize != 0 {
		return "", ErrInvalidCiphertext
	}

	key, iv := evpBytesToKey([]byte(passphrase), salt, 32, 16)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}

	decrypted := make([]byte, len(ciphertext))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(decrypted, ciphertext)

	unpadded, err := pkcs7Unpad(decrypted)
	if err != nil {
		return "", err
	}

	return string(unpadded), nil
}

func deriveKey(passphrase string) []byte {
	h := sha256.Sum256([]byte(passphrase))
	return h[:]
}

func evpBytesToKey(passphrase, salt []byte, keyLen, ivLen int) ([]byte, []byte) {
	totalLen := keyLen + ivLen
	derived := make([]byte, 0, totalLen)
	var prev []byte

	for len(derived) < totalLen {
		h := md5.New()
		if len(prev) > 0 {
			h.Write(prev)
		}
		h.Write(passphrase)
		h.Write(salt)
		prev = h.Sum(nil)
		derived = append(derived, prev...)
	}

	key := derived[:keyLen]
	iv := derived[keyLen:totalLen]
	return key, iv
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - (len(data) % blockSize)
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

func pkcs7Unpad(data []byte) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, ErrPadding
	}
	padding := int(data[length-1])
	if padding == 0 || padding > length || padding > aes.BlockSize {
		return nil, ErrPadding
	}
	for i := length - padding; i < length; i++ {
		if data[i] != byte(padding) {
			return nil, ErrPadding
		}
	}
	return data[:length-padding], nil
}

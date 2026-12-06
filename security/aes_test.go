package security_test

import (
	"strings"
	"testing"

	"github.com/viardex/viardex-go-libs/security"
)

func TestAESRotateAndDecryptFallback(t *testing.T) {
	oldEnc, err := security.EncryptLegacyCBC("pin-42", "old-key")
	if err != nil {
		t.Fatalf("EncryptLegacyCBC: %v", err)
	}
	rotated, err := security.RotateCiphertext(oldEnc, "old-key", "new-key")
	if err != nil {
		t.Fatalf("RotateCiphertext: %v", err)
	}
	plain, err := security.DecryptWithFallback(rotated, "new-key", "old-key")
	if err != nil || plain != "pin-42" {
		t.Fatalf("DecryptWithFallback: %q err=%v", plain, err)
	}
}

func TestAES256_EncryptDecryptRoundtrip(t *testing.T) {
	t.Parallel()
	passphrase := "BridgecardLiveSecretKey998877"
	plaintexts := []string{
		"1234",
		"0000",
		"9876",
		"A longer string with special chars !@#$%^&*()_+",
		"JSON string: {\"pin\":\"4321\"}",
	}

	for _, pt := range plaintexts {
		enc, err := security.Encrypt(pt, passphrase)
		if err != nil {
			t.Fatalf("failed to encrypt %q: %v", pt, err)
		}
		if !strings.HasPrefix(enc, "v1:") {
			t.Fatalf("expected v1: prefix, got %q", enc)
		}
		dec, err := security.Decrypt(enc, passphrase)
		if err != nil {
			t.Fatalf("failed to decrypt %q: %v", enc, err)
		}
		if dec != pt {
			t.Fatalf("expected plaintext %q, got %q", pt, dec)
		}
	}
}

func TestAES256_LegacyCBCCompatibility(t *testing.T) {
	t.Parallel()
	passphrase := "LegacyKeyForCards123"
	plaintexts := []string{"1234", "9999", "secret-pin"}

	for _, pt := range plaintexts {
		enc, err := security.EncryptLegacyCBC(pt, passphrase)
		if err != nil {
			t.Fatalf("failed to encrypt legacy CBC: %v", err)
		}
		if _, err := security.Decrypt(enc, passphrase); err == nil {
			t.Fatalf("expected standard Decrypt to reject unauthenticated legacy CBC ciphertext")
		}
		dec, err := security.DecryptLegacyCBC(enc, passphrase)
		if err != nil {
			t.Fatalf("failed to decrypt legacy CBC ciphertext explicitly: %v", err)
		}
		if dec != pt {
			t.Fatalf("expected plaintext %q, got %q", pt, dec)
		}
		decFb, err := security.DecryptWithLegacyFallback(enc, passphrase)
		if err != nil || decFb != pt {
			t.Fatalf("expected DecryptWithLegacyFallback to return %q, got %q err=%v", pt, decFb, err)
		}
		if _, err := security.DecryptWithFallback(enc, passphrase); err == nil {
			t.Fatalf("expected DecryptWithFallback to reject unauthenticated legacy CBC ciphertext")
		}
		decKeyFb, err := security.DecryptWithLegacyKeyFallback(enc, "wrong-key", passphrase)
		if err != nil || decKeyFb != pt {
			t.Fatalf("expected DecryptWithLegacyKeyFallback to return %q, got %q err=%v", pt, decKeyFb, err)
		}
	}
}

func TestAES256_WrongPassphraseAndInvalidCiphertext(t *testing.T) {
	t.Parallel()
	enc, err := security.Encrypt("1234", "CorrectSecretKey")
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}
	if _, err = security.Decrypt(enc, "WrongSecretKey"); err == nil {
		t.Fatal("expected decryption failure with wrong passphrase, got nil")
	}
	if _, err := security.Decrypt("invalid-base64-random-string", "key"); err == nil {
		t.Fatal("expected error on invalid ciphertext, got nil")
	}
}

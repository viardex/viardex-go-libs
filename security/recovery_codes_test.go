package security_test

import (
	"strings"
	"testing"

	"github.com/viardex/viardex-go-libs/security"
)

func TestRecoveryCodes_GenerateVerifyAndConsume(t *testing.T) {
	plain, hashes, err := security.GenerateRecoveryCodes(8)
	if err != nil {
		t.Fatalf("GenerateRecoveryCodes failed: %v", err)
	}
	if len(plain) != 8 || len(hashes) != 8 {
		t.Fatalf("expected 8 codes and 8 hashes, got %d / %d", len(plain), len(hashes))
	}

	// Verify normalized matching (lowercase, missing hyphen) and single-use consumption.
	target := strings.ToLower(strings.ReplaceAll(plain[2], "-", ""))
	matched, remaining := security.VerifyAndConsumeRecoveryCode(target, hashes)
	if !matched {
		t.Fatalf("expected normalized recovery code %q to match", target)
	}
	if len(remaining) != 7 {
		t.Fatalf("expected 7 remaining codes after consuming 1, got %d", len(remaining))
	}

	// Reusing the same code must fail.
	reused, stillRemaining := security.VerifyAndConsumeRecoveryCode(plain[2], remaining)
	if reused {
		t.Fatal("expected already-consumed recovery code to be rejected")
	}
	if len(stillRemaining) != 7 {
		t.Fatalf("expected remaining length 7, got %d", len(stillRemaining))
	}

	// Wrong code fails cleanly.
	badMatch, _ := security.VerifyAndConsumeRecoveryCode("INVALID-9999", remaining)
	if badMatch {
		t.Fatal("expected bogus recovery code not to match")
	}
}

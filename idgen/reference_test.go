package idgen_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/viardex/viardex-go-libs/idgen"
)

func TestGenerateReference(t *testing.T) {
	t.Parallel()
	ref1 := idgen.GenerateReference("TRF")
	parts := strings.Split(ref1, "|")
	if len(parts) != 3 {
		t.Fatalf("expected 3 pipe-separated parts, got %s", ref1)
	}
	if parts[0] != "TRF" || !strings.HasPrefix(parts[1], "VX") || len(parts[1]) != 9 {
		t.Fatalf("expected TRF|VX<7>|<num>, got %s", ref1)
	}
	if _, err := strconv.ParseUint(parts[2], 10, 64); err != nil {
		t.Fatalf("expected numeric suffix, got %q: %v", parts[2], err)
	}

	ref2 := idgen.GenerateReference("TRF")
	parts2 := strings.Split(ref2, "|")
	n1, _ := strconv.ParseUint(parts[2], 10, 64)
	n2, _ := strconv.ParseUint(parts2[2], 10, 64)
	if n2 <= n1 {
		t.Fatalf("expected strictly monotonic numeric suffix ordering: ref1=%s ref2=%s", ref1, ref2)
	}

	customDate := time.Date(2026, 10, 27, 0, 0, 0, 0, time.UTC)
	refCustom := idgen.GenerateReference("P2P",
		idgen.WithCustomDate(customDate),
		idgen.WithDelimiter("|"),
	)
	customParts := strings.Split(refCustom, "|")
	if len(customParts) != 4 || customParts[0] != "P2P" || customParts[1] != "20261027" || !strings.HasPrefix(customParts[2], "VX") || len(customParts[2]) != 9 {
		t.Fatalf("expected P2P|20261027|VX<7>|<num>, got %+v", customParts)
	}
	if _, err := strconv.ParseUint(customParts[3], 10, 64); err != nil {
		t.Fatalf("expected numeric suffix on dated ref, got %q: %v", customParts[3], err)
	}

	idem1 := idgen.GenerateIdempotentReference("ATP", "user-1", "idem-1")
	idem2 := idgen.GenerateIdempotentReference("ATP", "USER-1", "idem-1")
	if idem1 != idem2 {
		t.Fatalf("expected deterministic idempotent ref, got %s vs %s", idem1, idem2)
	}
	idemParts := strings.Split(idem1, "|")
	if len(idemParts) != 3 || idemParts[0] != "ATP" || !strings.HasPrefix(idemParts[1], "VX") || len(idem1) != 30 {
		t.Fatalf("expected ATP|VX<7>|<16digits> (len 30), got %q (len %d)", idem1, len(idem1))
	}
	if blank := idgen.GenerateIdempotentReference("ATP", "", "idem-1"); blank != "" {
		t.Fatalf("expected empty ref for blank scope, got %q", blank)
	}
}

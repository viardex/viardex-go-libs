package apperr_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/viardex/viardex-go-libs/apperr"
)

func TestErrorSentinelChaining(t *testing.T) {
	t.Parallel()

	base := apperr.NotFound("CARD_NOT_FOUND", "card not found")
	cause := errors.New("sql: no rows")
	wrapped := fmt.Errorf("lookup failed: %w", base.WithMessage("card 123 not found").WithError(cause))

	if !errors.Is(wrapped, base) {
		t.Fatal("expected wrapped error to match base sentinel via errors.Is")
	}
	if !errors.Is(wrapped, cause) {
		t.Fatal("expected wrapped error to match underlying cause via errors.Is")
	}

	ae, ok := apperr.As(wrapped)
	if !ok {
		t.Fatal("expected apperr.As to match *apperr.Error")
	}
	if ae.HTTPStatus() != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", ae.HTTPStatus())
	}
	if ae.Message != "card 123 not found" {
		t.Fatalf("expected overridden message, got %q", ae.Message)
	}
	if ae.Code != "CARD_NOT_FOUND" {
		t.Fatalf("expected code CARD_NOT_FOUND, got %q", ae.Code)
	}
}

func TestErrorKindsHTTPStatus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		err    *apperr.Error
		status int
		intErr bool
	}{
		{apperr.BadRequest("", "bad"), http.StatusBadRequest, false},
		{apperr.Unauthorized("", "unauth"), http.StatusUnauthorized, false},
		{apperr.Forbidden("", "forbid"), http.StatusForbidden, false},
		{apperr.NotFound("", "missing"), http.StatusNotFound, false},
		{apperr.Conflict("", "dup"), http.StatusConflict, false},
		{apperr.Unprocessable("", "invalid"), http.StatusUnprocessableEntity, false},
		{apperr.Locked("", "locked"), http.StatusLocked, false},
		{apperr.PreconditionRequired("", "otp"), http.StatusPreconditionRequired, false},
		{apperr.RateLimited("", "slow down"), http.StatusTooManyRequests, false},
		{apperr.NotImplemented("", "todo"), http.StatusNotImplemented, false},
		{apperr.BadGateway("", "upstream"), http.StatusBadGateway, false},
		{apperr.Unavailable("", "down"), http.StatusServiceUnavailable, false},
		{apperr.Internal("DB_ERR", errors.New("pq crash")), http.StatusInternalServerError, true},
	}

	for _, tc := range cases {
		if got := tc.err.HTTPStatus(); got != tc.status {
			t.Fatalf("status = %d, want %d", got, tc.status)
		}
		if got := tc.err.IsInternal(); got != tc.intErr {
			t.Fatalf("IsInternal = %v, want %v", got, tc.intErr)
		}
	}
}

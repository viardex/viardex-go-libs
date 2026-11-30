package strutil_test

import (
	"testing"

	"github.com/viardex/viardex-go-libs/strutil"
)

func TestNormalizeFulfillmentStatus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"successful", "fulfilled", true},
		{" FULFILLED ", "fulfilled", true},
		{"delivered", "fulfilled", true},
		{"failed", "failed", true},
		{"cancelled", "failed", true},
		{"pending", "created", true},
		{"created", "created", true},
		{"processing", "created", true},
		{"unknown", "", false},
		{"", "", false},
	}

	for _, tc := range cases {
		got, ok := strutil.NormalizeFulfillmentStatus(tc.in)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("NormalizeFulfillmentStatus(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}

	feCases := []struct {
		in   string
		want string
	}{
		{"fulfilled", "successful"},
		{"delivered", "successful"},
		{"failed", "failed"},
		{"cancelled", "failed"},
		{"reversed", "failed"},
		{"expired", "failed"},
		{"created", "pending"},
		{"processing", "pending"},
	}
	for _, tc := range feCases {
		if got := strutil.FulfillmentStatusToFrontend(tc.in); got != tc.want {
			t.Errorf("FulfillmentStatusToFrontend(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

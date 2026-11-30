package strutil_test

import (
	"testing"

	"github.com/viardex/viardex-go-libs/strutil"
)

func TestResolveAndNormalizeCountryName(t *testing.T) {
	cases := []struct {
		code string
		want string
	}{
		{"fi", "Finland"},
		{"QA", "Qatar"},
		{"kw", "Kuwait"},
		{"global", "Global"},
		{"EU", "Europe"},
		{"GB", "United Kingdom"},
		{"VA", "Vatican City"},
		{"VU", "Vanuatu"},
		{"WS", "Samoa"},
		{"TO", "Tonga"},
		{"PS", "Palestine"},
		{"NR", "Nauru"},
		{"MS", "Montserrat"},
		{"MR", "Mauritania"},
		{"LS", "Lesotho"},
		{"IC", "Canary Islands"},
		{"GW", "Guinea-Bissau"},
		{"CF", "Central African Republic"},
		{"BL", "Saint Barthelemy"},
		{"ZZ", "ZZ"},
	}

	for _, tc := range cases {
		if got := strutil.ResolveCountryName(tc.code); got != tc.want {
			t.Errorf("ResolveCountryName(%q) = %q, want %q", tc.code, got, tc.want)
		}
		if got := strutil.NormalizeCountryName(tc.code, tc.code); got != tc.want {
			t.Errorf("NormalizeCountryName(%q, %q) = %q, want %q", tc.code, tc.code, got, tc.want)
		}
		if got := strutil.NormalizeCountryName(tc.code, ""); got != tc.want {
			t.Errorf("NormalizeCountryName(%q, %q) = %q, want %q", tc.code, "", got, tc.want)
		}
	}

	if got := strutil.NormalizeCountryName("US", "United States (Continental)"); got != "United States (Continental)" {
		t.Errorf("NormalizeCountryName altered explicit custom label: got %q", got)
	}
}

package country_test

import (
	"testing"

	"github.com/viardex/viardex-go-libs/country"
)

func TestResolveAndNormalizeName(t *testing.T) {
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
		if got := country.ResolveName(tc.code); got != tc.want {
			t.Errorf("ResolveName(%q) = %q, want %q", tc.code, got, tc.want)
		}
		if got := country.NormalizeName(tc.code, tc.code); got != tc.want {
			t.Errorf("NormalizeName(%q, %q) = %q, want %q", tc.code, tc.code, got, tc.want)
		}
		if got := country.NormalizeName(tc.code, ""); got != tc.want {
			t.Errorf("NormalizeName(%q, %q) = %q, want %q", tc.code, "", got, tc.want)
		}
	}

	if got := country.NormalizeName("US", "United States (Continental)"); got != "United States (Continental)" {
		t.Errorf("NormalizeName altered explicit custom label: got %q", got)
	}
}

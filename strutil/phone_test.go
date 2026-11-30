package strutil

import "testing"

func TestFormatE164Phone(t *testing.T) {
	cases := []struct {
		dialCode string
		rawPhone string
		want     string
	}{
		{"+234", "8130690998", "+2348130690998"},
		{"+234", "08130690998", "+2348130690998"},
		{"+234", "+2348130690998", "+2348130690998"},
		{"+234", "2348130690998", "+2348130690998"},
		{"+234", "0813-069-0998", "+2348130690998"},
		{"+233", "0241234567", "+233241234567"},
		{"+234", "", ""},
		{"", "", ""},
	}

	for _, tc := range cases {
		got := FormatE164Phone(tc.dialCode, tc.rawPhone)
		if got != tc.want {
			t.Errorf("FormatE164Phone(%q, %q) = %q, want %q", tc.dialCode, tc.rawPhone, got, tc.want)
		}
	}
}

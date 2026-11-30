// Package phone normalizes phone numbers into E.164 international format.
package phone

import (
	"strings"
	"unicode"
)

func onlyDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FormatE164 normalizes a local or international phone string into E.164 format (e.g. "+2348130690998")
// using dialCode when rawPhone does not already carry a "+" country prefix.
func FormatE164(dialCode, rawPhone string) string {
	trimmed := strings.TrimSpace(rawPhone)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "+") {
		digits := onlyDigits(trimmed)
		if digits == "" {
			return ""
		}
		return "+" + digits
	}

	digits := onlyDigits(trimmed)
	if digits == "" {
		return ""
	}
	ccDigits := onlyDigits(dialCode)
	if ccDigits == "" {
		return digits
	}
	if strings.HasPrefix(digits, ccDigits) && len(digits) > len(ccDigits)+6 {
		return "+" + digits
	}

	national := strings.TrimLeft(digits, "0")
	if national == "" {
		return ""
	}
	return "+" + ccDigits + national
}

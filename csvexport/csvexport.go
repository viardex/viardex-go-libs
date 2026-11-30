// Package csvexport provides a uniform CSV writer with spreadsheet formula-injection neutralization.
package csvexport

import (
	"bytes"
	"encoding/csv"
)

// Write renders headers and each item mapped via mapRow into CSV bytes,
// neutralizing leading formula-injection characters while keeping valid negative decimals intact.
func Write[T any](headers []string, items []T, mapRow func(T) []string) ([]byte, error) {
	rows := make([][]string, len(items))
	for i, item := range items {
		rows[i] = mapRow(item)
	}
	return WriteRows(headers, rows)
}

// WriteRows renders headers and raw string rows into CSV bytes with formula-injection neutralization.
func WriteRows(headers []string, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if len(headers) > 0 {
		sanitizedHeaders := make([]string, len(headers))
		for i, h := range headers {
			sanitizedHeaders[i] = SanitizeCell(h)
		}
		if err := w.Write(sanitizedHeaders); err != nil {
			return nil, err
		}
	}

	for _, row := range rows {
		sanitized := make([]string, len(row))
		for i, cell := range row {
			sanitized[i] = SanitizeCell(cell)
		}
		if err := w.Write(sanitized); err != nil {
			return nil, err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// SanitizeCell neutralizes spreadsheet formula triggers (=, +, @, \t, \r, and non-numeric leading -).
func SanitizeCell(cell string) string {
	if cell == "" {
		return ""
	}
	switch cell[0] {
	case '=', '+', '@', '\t', '\r':
		return "'" + cell
	case '-':
		if isSignedDecimal(cell) {
			return cell
		}
		return "'" + cell
	default:
		return cell
	}
}

func isSignedDecimal(s string) bool {
	if len(s) < 2 || s[0] != '-' {
		return false
	}
	digits := 0
	seenDot := false
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			digits++
			continue
		}
		if c == '.' && !seenDot {
			seenDot = true
			continue
		}
		return false
	}
	return digits > 0
}

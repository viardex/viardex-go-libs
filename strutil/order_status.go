package strutil

import "strings"

// NormalizeFulfillmentStatus maps frontend/admin order status filter strings
// to canonical DB order_fulfillment_status enum string values.
func NormalizeFulfillmentStatus(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "successful", "fulfilled", "delivered":
		return "fulfilled", true
	case "failed", "cancelled":
		return "failed", true
	case "pending", "created", "processing":
		return "created", true
	default:
		return "", false
	}
}

// FulfillmentStatusToFrontend maps canonical DB order_fulfillment_status enum
// string values to user/admin frontend status strings ("successful", "failed", "pending").
func FulfillmentStatusToFrontend(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "fulfilled", "delivered":
		return "successful"
	case "failed", "cancelled", "reversed", "expired":
		return "failed"
	default:
		return "pending"
	}
}

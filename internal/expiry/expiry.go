// Package expiry classifies expires_at dates for inventory color-coding.
// Shared by every module that tracks perishable stock (Food, Water, and
// future modules like Medical).
package expiry

import "time"

type Status string

const (
	StatusNone    Status = "none" // no expiration date set
	StatusGood    Status = "good"
	StatusSoon    Status = "soon" // within the warning window
	StatusExpired Status = "expired"
)

// SoonWindowDays is how many days out counts as "expiring soon".
const SoonWindowDays = 30

// Classify returns the Status for a date string (YYYY-MM-DD, or empty for
// "does not expire") relative to now.
func Classify(expiresAt string, now time.Time) Status {
	if expiresAt == "" {
		return StatusNone
	}
	t, err := time.Parse("2006-01-02", expiresAt)
	if err != nil {
		return StatusNone
	}
	daysLeft := int(t.Sub(now.Truncate(24*time.Hour)).Hours() / 24)
	switch {
	case daysLeft < 0:
		return StatusExpired
	case daysLeft <= SoonWindowDays:
		return StatusSoon
	default:
		return StatusGood
	}
}

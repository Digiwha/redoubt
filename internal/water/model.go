// Package water manages the water_items inventory table.
package water

import (
	"time"

	"redoubt/internal/expiry"
)

// Item is a single water inventory entry.
type Item struct {
	ID                 int64
	Name               string
	Liters             float64
	PurificationMethod string
	ExpiresAt          string // YYYY-MM-DD, empty if not applicable
	Location           string
	Notes              string
	CreatedAt          string
	UpdatedAt          string
}

// Status classifies the item's expiration for list/dashboard color-coding.
func (i Item) Status() expiry.Status {
	return expiry.Classify(i.ExpiresAt, time.Now())
}

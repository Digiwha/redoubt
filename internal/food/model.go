// Package food manages the food_items inventory table.
package food

import (
	"time"

	"redoubt/internal/expiry"
)

// Item is a single food inventory entry.
type Item struct {
	ID              int64
	Name            string
	Category        string
	Quantity        float64
	Unit            string
	CaloriesPerUnit float64
	ExpiresAt       string // YYYY-MM-DD, empty if not applicable
	Location        string
	Notes           string
	CreatedAt       string
	UpdatedAt       string
}

// TotalCalories returns the item's total calorie contribution to stock.
func (i Item) TotalCalories() float64 {
	return i.Quantity * i.CaloriesPerUnit
}

// Status classifies the item's expiration for list/dashboard color-coding.
func (i Item) Status() expiry.Status {
	return expiry.Classify(i.ExpiresAt, time.Now())
}

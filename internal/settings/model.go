// Package settings manages the single household-wide settings row that
// other modules (starting with Food & Water's days-of-supply calculator)
// depend on.
package settings

// Settings holds household-wide preferences. There is exactly one row,
// with id = 1.
type Settings struct {
	HouseholdSize int
	Units         string
	LocationLabel string
	UpdatedAt     string
}

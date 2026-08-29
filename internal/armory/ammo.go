package armory

// Ammo is a flat, caliber-keyed round of ammunition inventory — not linked
// to a single firearm, since one caliber can serve multiple guns.
type Ammo struct {
	ID           int64
	Caliber      string
	Quantity     int64
	Type         string
	AcquiredDate string // YYYY-MM-DD, empty if unknown
	Location     string
	Notes        string
	CreatedAt    string
	UpdatedAt    string
}

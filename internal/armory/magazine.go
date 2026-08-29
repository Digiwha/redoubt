package armory

// Magazine is a flat, caliber-keyed magazine inventory entry — not linked
// to a single firearm, for the same reason as Ammo.
type Magazine struct {
	ID        int64
	Caliber   string
	Capacity  int64
	Quantity  int64
	Condition string
	Notes     string
	CreatedAt string
	UpdatedAt string
}

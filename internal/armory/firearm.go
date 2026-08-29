package armory

// Firearm is a single owned firearm.
type Firearm struct {
	ID           int64
	Name         string
	Make         string
	Model        string
	Caliber      string
	SerialNumber string
	AcquiredDate string // YYYY-MM-DD, empty if unknown
	RoundCount   int64
	Location     string
	Notes        string
	CreatedAt    string
	UpdatedAt    string
}

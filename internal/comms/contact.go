package comms

// Contact is a single roster entry.
type Contact struct {
	ID                 int64
	Name               string
	Callsign           string
	PreferredFrequency string
	Phone              string
	Notes              string
	CreatedAt          string
	UpdatedAt          string
}

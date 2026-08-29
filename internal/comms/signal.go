package comms

// SignalReport is a single signal report log entry.
type SignalReport struct {
	ID           int64
	LoggedAt     string // YYYY-MM-DD
	Contact      string
	FrequencyRef string
	Report       string
	Notes        string
	CreatedAt    string
	UpdatedAt    string
}

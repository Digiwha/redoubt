package comms

// Message is a single message log entry.
type Message struct {
	ID           int64
	LoggedAt     string // YYYY-MM-DD
	FromParty    string
	ToParty      string
	FrequencyRef string
	Summary      string
	Notes        string
	CreatedAt    string
	UpdatedAt    string
}

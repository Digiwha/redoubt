package comms

// Frequency is a single radio channel/frequency entry (GMRS/FRS/HAM/etc).
type Frequency struct {
	ID           int64
	Label        string
	FrequencyMHz string
	Mode         string
	Tone         string
	Notes        string
	CreatedAt    string
	UpdatedAt    string
}

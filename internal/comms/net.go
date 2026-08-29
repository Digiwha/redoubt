package comms

// NetSchedule is a recurring radio net entry.
type NetSchedule struct {
	ID           int64
	Name         string
	FrequencyRef string
	DayTime      string
	Notes        string
	CreatedAt    string
	UpdatedAt    string
}

package armory

// MaintenanceEntry is a single cleaning/inspection/repair log entry against
// a firearm. FirearmName is populated via join for display and is not a
// persisted column.
type MaintenanceEntry struct {
	ID          int64
	FirearmID   int64
	FirearmName string
	PerformedAt string // YYYY-MM-DD
	Description string
	RoundsFired int64
	Notes       string
	CreatedAt   string
	UpdatedAt   string
}

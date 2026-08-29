package settings

import (
	"database/sql"
	"fmt"
	"time"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// EnsureSeed inserts the settings row with the given defaults if it does
// not already exist. It is a no-op on every run after the first.
func (s *Store) EnsureSeed(householdSize int, units string) error {
	_, err := s.db.Exec(`
		INSERT INTO settings (id, household_size, units, location_label, updated_at)
		VALUES (1, ?, ?, '', ?)
		ON CONFLICT (id) DO NOTHING
	`, householdSize, units, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("seeding settings: %w", err)
	}
	return nil
}

func (s *Store) Get() (Settings, error) {
	var st Settings
	err := s.db.QueryRow(`
		SELECT household_size, units, location_label, updated_at
		FROM settings WHERE id = 1
	`).Scan(&st.HouseholdSize, &st.Units, &st.LocationLabel, &st.UpdatedAt)
	if err != nil {
		return Settings{}, fmt.Errorf("loading settings: %w", err)
	}
	return st, nil
}

func (s *Store) Update(st Settings) error {
	_, err := s.db.Exec(`
		UPDATE settings
		SET household_size = ?, units = ?, location_label = ?, updated_at = ?
		WHERE id = 1
	`, st.HouseholdSize, st.Units, st.LocationLabel, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("updating settings: %w", err)
	}
	return nil
}

// Package comms manages radio frequencies, the contact roster, net
// schedules, the message log, and signal reports.
package comms

import (
	"database/sql"
	"fmt"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// CountFrequencies returns the number of radio frequencies on record.
func (s *Store) CountFrequencies() (int64, error) {
	var n int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM frequencies`).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting frequencies: %w", err)
	}
	return n, nil
}

// CountContacts returns the number of roster contacts on record.
func (s *Store) CountContacts() (int64, error) {
	var n int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM contacts`).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting contacts: %w", err)
	}
	return n, nil
}

// CountNetSchedules returns the number of recurring net schedules on record.
func (s *Store) CountNetSchedules() (int64, error) {
	var n int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM net_schedules`).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting net schedules: %w", err)
	}
	return n, nil
}

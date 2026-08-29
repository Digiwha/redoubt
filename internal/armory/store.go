// Package armory manages firearms, ammunition, magazines, and their
// maintenance log.
package armory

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

// CountFirearms returns the number of firearms on record.
func (s *Store) CountFirearms() (int64, error) {
	var n int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM firearms`).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting firearms: %w", err)
	}
	return n, nil
}

// TotalAmmoRounds sums the quantity column across all ammunition entries.
func (s *Store) TotalAmmoRounds() (int64, error) {
	var n int64
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(quantity), 0) FROM ammunition`).Scan(&n); err != nil {
		return 0, fmt.Errorf("summing ammo rounds: %w", err)
	}
	return n, nil
}

// TotalMagazines sums the quantity column across all magazine entries.
func (s *Store) TotalMagazines() (int64, error) {
	var n int64
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(quantity), 0) FROM magazines`).Scan(&n); err != nil {
		return 0, fmt.Errorf("summing magazines: %w", err)
	}
	return n, nil
}

// Package comms manages radio frequencies, the contact roster, net
// schedules, the message log, and signal reports.
package comms

import "database/sql"

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

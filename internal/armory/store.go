// Package armory manages firearms, ammunition, magazines, and their
// maintenance log.
package armory

import "database/sql"

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

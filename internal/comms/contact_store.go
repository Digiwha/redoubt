package comms

import (
	"fmt"
	"time"
)

func (s *Store) ListContacts() ([]Contact, error) {
	rows, err := s.db.Query(`
		SELECT id, name, callsign, preferred_frequency, phone, notes, created_at, updated_at
		FROM contacts
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing contacts: %w", err)
	}
	defer rows.Close()

	var items []Contact
	for rows.Next() {
		var it Contact
		if err := rows.Scan(&it.ID, &it.Name, &it.Callsign, &it.PreferredFrequency, &it.Phone,
			&it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning contact: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetContact(id int64) (Contact, error) {
	var it Contact
	err := s.db.QueryRow(`
		SELECT id, name, callsign, preferred_frequency, phone, notes, created_at, updated_at
		FROM contacts WHERE id = ?
	`, id).Scan(&it.ID, &it.Name, &it.Callsign, &it.PreferredFrequency, &it.Phone,
		&it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Contact{}, fmt.Errorf("loading contact %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateContact(it Contact) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO contacts (name, callsign, preferred_frequency, phone, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, it.Name, it.Callsign, it.PreferredFrequency, it.Phone, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating contact: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateContact(it Contact) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE contacts
		SET name = ?, callsign = ?, preferred_frequency = ?, phone = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.Name, it.Callsign, it.PreferredFrequency, it.Phone, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating contact %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteContact(id int64) error {
	_, err := s.db.Exec(`DELETE FROM contacts WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting contact %d: %w", id, err)
	}
	return nil
}

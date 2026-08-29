package comms

import (
	"fmt"
	"time"
)

func (s *Store) ListFrequencies() ([]Frequency, error) {
	rows, err := s.db.Query(`
		SELECT id, label, frequency_mhz, mode, tone, notes, created_at, updated_at
		FROM frequencies
		ORDER BY label ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing frequencies: %w", err)
	}
	defer rows.Close()

	var items []Frequency
	for rows.Next() {
		var it Frequency
		if err := rows.Scan(&it.ID, &it.Label, &it.FrequencyMHz, &it.Mode, &it.Tone,
			&it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning frequency: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetFrequency(id int64) (Frequency, error) {
	var it Frequency
	err := s.db.QueryRow(`
		SELECT id, label, frequency_mhz, mode, tone, notes, created_at, updated_at
		FROM frequencies WHERE id = ?
	`, id).Scan(&it.ID, &it.Label, &it.FrequencyMHz, &it.Mode, &it.Tone,
		&it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Frequency{}, fmt.Errorf("loading frequency %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateFrequency(it Frequency) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO frequencies (label, frequency_mhz, mode, tone, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, it.Label, it.FrequencyMHz, it.Mode, it.Tone, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating frequency: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateFrequency(it Frequency) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE frequencies
		SET label = ?, frequency_mhz = ?, mode = ?, tone = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.Label, it.FrequencyMHz, it.Mode, it.Tone, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating frequency %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteFrequency(id int64) error {
	_, err := s.db.Exec(`DELETE FROM frequencies WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting frequency %d: %w", id, err)
	}
	return nil
}

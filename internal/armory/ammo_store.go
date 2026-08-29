package armory

import (
	"fmt"
	"time"
)

func (s *Store) ListAmmo() ([]Ammo, error) {
	rows, err := s.db.Query(`
		SELECT id, caliber, quantity, type, COALESCE(acquired_date, ''), location, notes, created_at, updated_at
		FROM ammunition
		ORDER BY caliber ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing ammunition: %w", err)
	}
	defer rows.Close()

	var items []Ammo
	for rows.Next() {
		var it Ammo
		if err := rows.Scan(&it.ID, &it.Caliber, &it.Quantity, &it.Type, &it.AcquiredDate,
			&it.Location, &it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning ammunition: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetAmmo(id int64) (Ammo, error) {
	var it Ammo
	err := s.db.QueryRow(`
		SELECT id, caliber, quantity, type, COALESCE(acquired_date, ''), location, notes, created_at, updated_at
		FROM ammunition WHERE id = ?
	`, id).Scan(&it.ID, &it.Caliber, &it.Quantity, &it.Type, &it.AcquiredDate,
		&it.Location, &it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Ammo{}, fmt.Errorf("loading ammunition %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateAmmo(it Ammo) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO ammunition (caliber, quantity, type, acquired_date, location, notes, created_at, updated_at)
		VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?)
	`, it.Caliber, it.Quantity, it.Type, it.AcquiredDate, it.Location, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating ammunition: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateAmmo(it Ammo) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE ammunition
		SET caliber = ?, quantity = ?, type = ?, acquired_date = NULLIF(?, ''), location = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.Caliber, it.Quantity, it.Type, it.AcquiredDate, it.Location, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating ammunition %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteAmmo(id int64) error {
	_, err := s.db.Exec(`DELETE FROM ammunition WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting ammunition %d: %w", id, err)
	}
	return nil
}

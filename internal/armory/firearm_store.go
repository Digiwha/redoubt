package armory

import (
	"fmt"
	"time"
)

func (s *Store) ListFirearms() ([]Firearm, error) {
	rows, err := s.db.Query(`
		SELECT id, name, make, model, caliber, serial_number,
		       COALESCE(acquired_date, ''), round_count, location, notes, created_at, updated_at
		FROM firearms
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing firearms: %w", err)
	}
	defer rows.Close()

	var items []Firearm
	for rows.Next() {
		var it Firearm
		if err := rows.Scan(&it.ID, &it.Name, &it.Make, &it.Model, &it.Caliber, &it.SerialNumber,
			&it.AcquiredDate, &it.RoundCount, &it.Location, &it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning firearm: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetFirearm(id int64) (Firearm, error) {
	var it Firearm
	err := s.db.QueryRow(`
		SELECT id, name, make, model, caliber, serial_number,
		       COALESCE(acquired_date, ''), round_count, location, notes, created_at, updated_at
		FROM firearms WHERE id = ?
	`, id).Scan(&it.ID, &it.Name, &it.Make, &it.Model, &it.Caliber, &it.SerialNumber,
		&it.AcquiredDate, &it.RoundCount, &it.Location, &it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Firearm{}, fmt.Errorf("loading firearm %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateFirearm(it Firearm) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO firearms
			(name, make, model, caliber, serial_number, acquired_date, round_count, location, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?)
	`, it.Name, it.Make, it.Model, it.Caliber, it.SerialNumber, it.AcquiredDate, it.RoundCount,
		it.Location, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating firearm: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateFirearm(it Firearm) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE firearms
		SET name = ?, make = ?, model = ?, caliber = ?, serial_number = ?,
		    acquired_date = NULLIF(?, ''), round_count = ?, location = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.Name, it.Make, it.Model, it.Caliber, it.SerialNumber, it.AcquiredDate, it.RoundCount,
		it.Location, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating firearm %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteFirearm(id int64) error {
	_, err := s.db.Exec(`DELETE FROM firearms WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting firearm %d: %w", id, err)
	}
	return nil
}

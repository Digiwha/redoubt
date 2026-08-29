package armory

import (
	"fmt"
	"time"
)

func (s *Store) ListMagazines() ([]Magazine, error) {
	rows, err := s.db.Query(`
		SELECT id, caliber, capacity, quantity, condition, notes, created_at, updated_at
		FROM magazines
		ORDER BY caliber ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing magazines: %w", err)
	}
	defer rows.Close()

	var items []Magazine
	for rows.Next() {
		var it Magazine
		if err := rows.Scan(&it.ID, &it.Caliber, &it.Capacity, &it.Quantity, &it.Condition,
			&it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning magazine: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetMagazine(id int64) (Magazine, error) {
	var it Magazine
	err := s.db.QueryRow(`
		SELECT id, caliber, capacity, quantity, condition, notes, created_at, updated_at
		FROM magazines WHERE id = ?
	`, id).Scan(&it.ID, &it.Caliber, &it.Capacity, &it.Quantity, &it.Condition,
		&it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Magazine{}, fmt.Errorf("loading magazine %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateMagazine(it Magazine) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO magazines (caliber, capacity, quantity, condition, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, it.Caliber, it.Capacity, it.Quantity, it.Condition, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating magazine: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateMagazine(it Magazine) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE magazines
		SET caliber = ?, capacity = ?, quantity = ?, condition = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.Caliber, it.Capacity, it.Quantity, it.Condition, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating magazine %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteMagazine(id int64) error {
	_, err := s.db.Exec(`DELETE FROM magazines WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting magazine %d: %w", id, err)
	}
	return nil
}

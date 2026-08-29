package food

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

func (s *Store) List() ([]Item, error) {
	rows, err := s.db.Query(`
		SELECT id, name, category, quantity, unit, calories_per_unit,
		       COALESCE(expires_at, ''), location, notes, created_at, updated_at
		FROM food_items
		ORDER BY
			CASE WHEN expires_at IS NULL OR expires_at = '' THEN 1 ELSE 0 END,
			expires_at ASC,
			name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing food items: %w", err)
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Name, &it.Category, &it.Quantity, &it.Unit,
			&it.CaloriesPerUnit, &it.ExpiresAt, &it.Location, &it.Notes,
			&it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning food item: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) Get(id int64) (Item, error) {
	var it Item
	err := s.db.QueryRow(`
		SELECT id, name, category, quantity, unit, calories_per_unit,
		       COALESCE(expires_at, ''), location, notes, created_at, updated_at
		FROM food_items WHERE id = ?
	`, id).Scan(&it.ID, &it.Name, &it.Category, &it.Quantity, &it.Unit,
		&it.CaloriesPerUnit, &it.ExpiresAt, &it.Location, &it.Notes,
		&it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Item{}, fmt.Errorf("loading food item %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) Create(it Item) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO food_items
			(name, category, quantity, unit, calories_per_unit, expires_at, location, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?)
	`, it.Name, it.Category, it.Quantity, it.Unit, it.CaloriesPerUnit, it.ExpiresAt,
		it.Location, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating food item: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) Update(it Item) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE food_items
		SET name = ?, category = ?, quantity = ?, unit = ?, calories_per_unit = ?,
		    expires_at = NULLIF(?, ''), location = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.Name, it.Category, it.Quantity, it.Unit, it.CaloriesPerUnit, it.ExpiresAt,
		it.Location, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating food item %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) Delete(id int64) error {
	_, err := s.db.Exec(`DELETE FROM food_items WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting food item %d: %w", id, err)
	}
	return nil
}

// ExpiringWithin returns items whose expires_at falls within the next n days
// (inclusive of already-expired items).
func (s *Store) ExpiringWithin(days int) ([]Item, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, days).Format("2006-01-02")
	rows, err := s.db.Query(`
		SELECT id, name, category, quantity, unit, calories_per_unit,
		       COALESCE(expires_at, ''), location, notes, created_at, updated_at
		FROM food_items
		WHERE expires_at IS NOT NULL AND expires_at != '' AND expires_at <= ?
		ORDER BY expires_at ASC
	`, cutoff)
	if err != nil {
		return nil, fmt.Errorf("listing expiring food items: %w", err)
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Name, &it.Category, &it.Quantity, &it.Unit,
			&it.CaloriesPerUnit, &it.ExpiresAt, &it.Location, &it.Notes,
			&it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning food item: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// TotalCalories sums calories across all food_items.
func (s *Store) TotalCalories() (float64, error) {
	var total float64
	err := s.db.QueryRow(`SELECT COALESCE(SUM(quantity * calories_per_unit), 0) FROM food_items`).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("summing food calories: %w", err)
	}
	return total, nil
}

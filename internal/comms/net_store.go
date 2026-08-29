package comms

import (
	"fmt"
	"time"
)

func (s *Store) ListNetSchedules() ([]NetSchedule, error) {
	rows, err := s.db.Query(`
		SELECT id, name, frequency_ref, day_time, notes, created_at, updated_at
		FROM net_schedules
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing net schedules: %w", err)
	}
	defer rows.Close()

	var items []NetSchedule
	for rows.Next() {
		var it NetSchedule
		if err := rows.Scan(&it.ID, &it.Name, &it.FrequencyRef, &it.DayTime,
			&it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning net schedule: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetNetSchedule(id int64) (NetSchedule, error) {
	var it NetSchedule
	err := s.db.QueryRow(`
		SELECT id, name, frequency_ref, day_time, notes, created_at, updated_at
		FROM net_schedules WHERE id = ?
	`, id).Scan(&it.ID, &it.Name, &it.FrequencyRef, &it.DayTime,
		&it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return NetSchedule{}, fmt.Errorf("loading net schedule %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateNetSchedule(it NetSchedule) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO net_schedules (name, frequency_ref, day_time, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, it.Name, it.FrequencyRef, it.DayTime, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating net schedule: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateNetSchedule(it NetSchedule) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE net_schedules
		SET name = ?, frequency_ref = ?, day_time = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.Name, it.FrequencyRef, it.DayTime, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating net schedule %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteNetSchedule(id int64) error {
	_, err := s.db.Exec(`DELETE FROM net_schedules WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting net schedule %d: %w", id, err)
	}
	return nil
}

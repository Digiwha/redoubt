package armory

import (
	"database/sql"
	"fmt"
	"time"
)

func (s *Store) ListMaintenance() ([]MaintenanceEntry, error) {
	rows, err := s.db.Query(`
		SELECT m.id, m.firearm_id, f.name, m.performed_at, m.description, m.rounds_fired,
		       m.notes, m.created_at, m.updated_at
		FROM maintenance_log m
		JOIN firearms f ON f.id = m.firearm_id
		ORDER BY m.performed_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing maintenance log: %w", err)
	}
	defer rows.Close()

	var items []MaintenanceEntry
	for rows.Next() {
		var it MaintenanceEntry
		if err := rows.Scan(&it.ID, &it.FirearmID, &it.FirearmName, &it.PerformedAt, &it.Description,
			&it.RoundsFired, &it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning maintenance entry: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetMaintenance(id int64) (MaintenanceEntry, error) {
	var it MaintenanceEntry
	err := s.db.QueryRow(`
		SELECT m.id, m.firearm_id, f.name, m.performed_at, m.description, m.rounds_fired,
		       m.notes, m.created_at, m.updated_at
		FROM maintenance_log m
		JOIN firearms f ON f.id = m.firearm_id
		WHERE m.id = ?
	`, id).Scan(&it.ID, &it.FirearmID, &it.FirearmName, &it.PerformedAt, &it.Description,
		&it.RoundsFired, &it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return MaintenanceEntry{}, fmt.Errorf("loading maintenance entry %d: %w", id, err)
	}
	return it, nil
}

// CreateMaintenance inserts the entry and, if RoundsFired > 0, bumps the
// owning firearm's round_count by that amount, in one transaction.
func (s *Store) CreateMaintenance(it MaintenanceEntry) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("creating maintenance entry: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(`
		INSERT INTO maintenance_log (firearm_id, performed_at, description, rounds_fired, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, it.FirearmID, it.PerformedAt, it.Description, it.RoundsFired, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating maintenance entry: %w", err)
	}
	if it.RoundsFired != 0 {
		if err := bumpRoundCount(tx, it.FirearmID, it.RoundsFired); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("creating maintenance entry: %w", err)
	}
	return res.LastInsertId()
}

// UpdateMaintenance updates the entry and adjusts the owning firearm's
// round_count by the delta between the old and new RoundsFired values, in
// one transaction. If the entry was reassigned to a different firearm, the
// old firearm is credited back and the new firearm is debited.
func (s *Store) UpdateMaintenance(it MaintenanceEntry) error {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("updating maintenance entry %d: %w", it.ID, err)
	}
	defer tx.Rollback()

	var oldFirearmID, oldRoundsFired int64
	if err := tx.QueryRow(`SELECT firearm_id, rounds_fired FROM maintenance_log WHERE id = ?`, it.ID).
		Scan(&oldFirearmID, &oldRoundsFired); err != nil {
		return fmt.Errorf("updating maintenance entry %d: %w", it.ID, err)
	}

	if _, err := tx.Exec(`
		UPDATE maintenance_log
		SET firearm_id = ?, performed_at = ?, description = ?, rounds_fired = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.FirearmID, it.PerformedAt, it.Description, it.RoundsFired, it.Notes, now, it.ID); err != nil {
		return fmt.Errorf("updating maintenance entry %d: %w", it.ID, err)
	}

	if oldFirearmID == it.FirearmID {
		if delta := it.RoundsFired - oldRoundsFired; delta != 0 {
			if err := bumpRoundCount(tx, it.FirearmID, delta); err != nil {
				return err
			}
		}
	} else {
		if oldRoundsFired != 0 {
			if err := bumpRoundCount(tx, oldFirearmID, -oldRoundsFired); err != nil {
				return err
			}
		}
		if it.RoundsFired != 0 {
			if err := bumpRoundCount(tx, it.FirearmID, it.RoundsFired); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("updating maintenance entry %d: %w", it.ID, err)
	}
	return nil
}

// DeleteMaintenance removes the entry and credits its rounds_fired back off
// the owning firearm's round_count, in one transaction.
func (s *Store) DeleteMaintenance(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("deleting maintenance entry %d: %w", id, err)
	}
	defer tx.Rollback()

	var firearmID, roundsFired int64
	if err := tx.QueryRow(`SELECT firearm_id, rounds_fired FROM maintenance_log WHERE id = ?`, id).
		Scan(&firearmID, &roundsFired); err != nil {
		return fmt.Errorf("deleting maintenance entry %d: %w", id, err)
	}

	if _, err := tx.Exec(`DELETE FROM maintenance_log WHERE id = ?`, id); err != nil {
		return fmt.Errorf("deleting maintenance entry %d: %w", id, err)
	}
	if roundsFired != 0 {
		if err := bumpRoundCount(tx, firearmID, -roundsFired); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("deleting maintenance entry %d: %w", id, err)
	}
	return nil
}

func bumpRoundCount(tx *sql.Tx, firearmID, delta int64) error {
	if _, err := tx.Exec(`UPDATE firearms SET round_count = round_count + ? WHERE id = ?`, delta, firearmID); err != nil {
		return fmt.Errorf("adjusting round count for firearm %d: %w", firearmID, err)
	}
	return nil
}

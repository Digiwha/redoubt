package comms

import (
	"fmt"
	"time"
)

func (s *Store) ListSignalReports() ([]SignalReport, error) {
	rows, err := s.db.Query(`
		SELECT id, logged_at, contact, frequency_ref, report, notes, created_at, updated_at
		FROM signal_reports
		ORDER BY logged_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing signal reports: %w", err)
	}
	defer rows.Close()

	var items []SignalReport
	for rows.Next() {
		var it SignalReport
		if err := rows.Scan(&it.ID, &it.LoggedAt, &it.Contact, &it.FrequencyRef,
			&it.Report, &it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning signal report: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetSignalReport(id int64) (SignalReport, error) {
	var it SignalReport
	err := s.db.QueryRow(`
		SELECT id, logged_at, contact, frequency_ref, report, notes, created_at, updated_at
		FROM signal_reports WHERE id = ?
	`, id).Scan(&it.ID, &it.LoggedAt, &it.Contact, &it.FrequencyRef,
		&it.Report, &it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return SignalReport{}, fmt.Errorf("loading signal report %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateSignalReport(it SignalReport) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO signal_reports (logged_at, contact, frequency_ref, report, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, it.LoggedAt, it.Contact, it.FrequencyRef, it.Report, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating signal report: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateSignalReport(it SignalReport) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE signal_reports
		SET logged_at = ?, contact = ?, frequency_ref = ?, report = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.LoggedAt, it.Contact, it.FrequencyRef, it.Report, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating signal report %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteSignalReport(id int64) error {
	_, err := s.db.Exec(`DELETE FROM signal_reports WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting signal report %d: %w", id, err)
	}
	return nil
}

package comms

import (
	"fmt"
	"time"
)

func (s *Store) ListMessages() ([]Message, error) {
	rows, err := s.db.Query(`
		SELECT id, logged_at, from_party, to_party, frequency_ref, summary, notes, created_at, updated_at
		FROM message_log
		ORDER BY logged_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listing message log: %w", err)
	}
	defer rows.Close()

	var items []Message
	for rows.Next() {
		var it Message
		if err := rows.Scan(&it.ID, &it.LoggedAt, &it.FromParty, &it.ToParty, &it.FrequencyRef,
			&it.Summary, &it.Notes, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning message: %w", err)
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) GetMessage(id int64) (Message, error) {
	var it Message
	err := s.db.QueryRow(`
		SELECT id, logged_at, from_party, to_party, frequency_ref, summary, notes, created_at, updated_at
		FROM message_log WHERE id = ?
	`, id).Scan(&it.ID, &it.LoggedAt, &it.FromParty, &it.ToParty, &it.FrequencyRef,
		&it.Summary, &it.Notes, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Message{}, fmt.Errorf("loading message %d: %w", id, err)
	}
	return it, nil
}

func (s *Store) CreateMessage(it Message) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(`
		INSERT INTO message_log (logged_at, from_party, to_party, frequency_ref, summary, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, it.LoggedAt, it.FromParty, it.ToParty, it.FrequencyRef, it.Summary, it.Notes, now, now)
	if err != nil {
		return 0, fmt.Errorf("creating message: %w", err)
	}
	return res.LastInsertId()
}

func (s *Store) UpdateMessage(it Message) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(`
		UPDATE message_log
		SET logged_at = ?, from_party = ?, to_party = ?, frequency_ref = ?, summary = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, it.LoggedAt, it.FromParty, it.ToParty, it.FrequencyRef, it.Summary, it.Notes, now, it.ID)
	if err != nil {
		return fmt.Errorf("updating message %d: %w", it.ID, err)
	}
	return nil
}

func (s *Store) DeleteMessage(id int64) error {
	_, err := s.db.Exec(`DELETE FROM message_log WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting message %d: %w", id, err)
	}
	return nil
}

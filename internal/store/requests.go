package store

import (
	"database/sql"
	"strings"
)

type HumanRequest struct {
	ID      int64
	Prompt  string
	Handled bool
}

// IsAgentDelivery recognizes the manager envelope even when the CLI
// prepends a notice. Requiring the fence as well as the embedded header
// keeps a human question about the header itself visible.
func IsAgentDelivery(text string) bool {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "[agent-manager]") || strings.HasPrefix(text, "----CROSS-SESSION-MESSAGE-") {
		return true
	}
	return strings.Contains(text, "----CROSS-SESSION-MESSAGE-") &&
		(strings.Contains(text, "[agent-manager] Message from ") || strings.Count(text, "----CROSS-SESSION-MESSAGE-") >= 2)
}

func addHumanRequest(tx *sql.Tx, id, prompt string) error {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || IsAgentDelivery(prompt) || strings.HasPrefix(prompt, "/") && !strings.ContainsAny(prompt, " \n") {
		return nil
	}
	_, err := tx.Exec(`INSERT INTO human_requests(session_id,prompt) VALUES(?,?)`, id, prompt)
	return err
}

func (s *Store) HumanRequests(id string) ([]HumanRequest, error) {
	rows, err := s.db.Query(`SELECT id,prompt,handled FROM human_requests WHERE session_id=? ORDER BY id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var requests []HumanRequest
	for rows.Next() {
		var r HumanRequest
		if err := rows.Scan(&r.ID, &r.Prompt, &r.Handled); err != nil {
			return nil, err
		}
		requests = append(requests, r)
	}
	return requests, rows.Err()
}

func (s *Store) SetRequestHandled(session string, id int64, handled bool) error {
	result, err := s.db.Exec(`UPDATE human_requests SET handled=? WHERE session_id=? AND id=?`, handled, session, id)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Track an earlier turn only when the user pins it from conversation history.
func (s *Store) TrackRequest(expected Session, prompt string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var created int64
	if err := tx.QueryRow(`SELECT created_at FROM sessions WHERE id=?`, expected.ID).Scan(&created); err != nil {
		return err
	}
	if !decodeTime(created).Equal(expected.CreatedAt) {
		return ErrSessionGone
	}
	if err := addHumanRequest(tx, expected.ID, prompt); err != nil {
		return err
	}
	return tx.Commit()
}

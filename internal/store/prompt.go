package store

import "fmt"

// SetLastPromptForLaunch records a typed draft only while the captured pane
// incarnation still owns this session row. The comparison and write are one
// SQLite statement, so a concurrent relaunch cannot inherit an older draft.
func (s *Store) SetLastPromptForLaunch(expected Session, prompt string) error {
	return s.recordHumanPrompt(expected, prompt, false)
}

// RecordQuickSendForLaunch also acknowledges the old alert and clears
// a flag set by hand, as clearFlag does.
func (s *Store) RecordQuickSendForLaunch(expected Session, prompt string) error {
	return s.recordHumanPrompt(expected, prompt, true)
}

func (s *Store) recordHumanPrompt(expected Session, prompt string, quick bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	set := `last_prompt = ?`
	if quick {
		set += `, acked = 0, ` + clearFlag
	}
	result, err := tx.Exec(`UPDATE sessions SET `+set+`
 WHERE id = ?
 AND (created_at = ? OR (created_at > 0 AND created_at < ? AND created_at = ?))
 AND (agent_launched_at = ? OR (agent_launched_at > 0 AND agent_launched_at < ? AND agent_launched_at = ?))
 AND tmux_socket = ?`,
		prompt, expected.ID,
		encodeTime(expected.CreatedAt), secondsCeiling, expected.CreatedAt.Unix(),
		encodeTime(expected.AgentLaunchedAt), secondsCeiling, expected.AgentLaunchedAt.Unix(), expected.TmuxSocket)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("session %s changed before its typed prompt was recorded", expected.ID)
	}
	if err := addHumanRequest(tx, expected.ID, prompt); err != nil {
		return err
	}
	return tx.Commit()
}

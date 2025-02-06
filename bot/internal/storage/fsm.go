package storage

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

func (p *pcq) SetUserFsmState(userTgID int64, state string) error {
	_, err := p.db.Query("INSERT into fsm_state (user_telegram_id, state_key) VALUES($1,$2);", userTgID, state)
	return err
}

func (p *pcq) GetUserFsmState(userTgID int64) (string, error) {
	var state string
	err := p.db.Get(&state, "SELECT state_key FROM fsm_state WHERE user_telegram_id = $1 order by created_at desc limit 1", userTgID)
	if err != nil {
		pqErr, ok := err.(*pq.Error)
		if ok && pqErr.Code == "P0002" {
			return "", nil
		}
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return state, err
}

func (p *pcq) GetUserFsmPrevState(userTgID int64) (string, error) {
	var state string
	err := p.db.Get(&state, "SELECT state_key FROM fsm_state WHERE user_telegram_id = $1 and state_key NOT LIKE 'support%'  order by created_at desc limit 1 ", userTgID)
	if err != nil {
		pqErr, ok := err.(*pq.Error)
		if ok && pqErr.Code == "P0002" {
			return "", nil
		}
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return state, err
}

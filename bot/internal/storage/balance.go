package storage

import (
	"context"
)

func (s *pcq) GetSetBalance(ctx context.Context, userID string, defaultBalance int) (int, error) {
	var balance int
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}

	defer func() {
		if err != nil {
			tx.Rollback()
			return
		}
		tx.Commit()
	}()
	// rows := &sql.Rows{}
	rows, err := tx.QueryContext(ctx,
		`Insert into balances (
			user_id, balance_value, created_at, updated_at) values ($1, $2, now(), now()) 
			ON CONFLICT (user_id) DO NOTHING;`, userID, defaultBalance)
	if err != nil {
		return 0, err
	}
	rows.Close()

	rows, err = tx.QueryContext(ctx, `Select balance_value from balances where user_id = $1`, userID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	if rows.Next() {
		err = rows.Scan(&balance)
		if err != nil {
			return 0, err
		}
	}
	return balance, nil
}

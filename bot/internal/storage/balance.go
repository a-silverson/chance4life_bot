package storage

import (
	"context"
)

func (s *pcq) GetSetBalance(ctx context.Context, userID int64, initBalance, permanentBalance int) (int, error) {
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
			ON CONFLICT (user_id) DO UPDATE SET balance_value = $3;`, userID, initBalance, permanentBalance)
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

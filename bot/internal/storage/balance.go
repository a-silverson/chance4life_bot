package storage

import (
	"context"
	"database/sql"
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
	rows := &sql.Rows{}
	rows, err = tx.QueryContext(ctx,
		`Insert into balance (user_id, amount) values ($1, $2) 
		on conflict (user_id) do nothing;`, userID, defaultBalance)
	if err != nil {
		return 0, err
	}
	rows.Close()
	rows, err = tx.QueryContext(ctx, `Select amount from balance where user_id = $1`, userID)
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

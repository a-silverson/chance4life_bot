package storage

import (
	"bot/internal/models"
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

func (s *pcq) GetWithdrawalsByUserID(ctx context.Context, userID string) (*models.Withdrawal, error) {
	withdrawals := models.Withdrawal{}
	rows := s.db.QueryRowContext(ctx, "SELECT * FROM withdrawal WHERE user_id = $1 order by updated_by limit 1", userID)
	err := rows.Scan(&withdrawals.ID, &withdrawals.TgID, &withdrawals.Amount, &withdrawals.Status, &withdrawals.UpdatedAt, &withdrawals.UpdatedBy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &withdrawals, nil
}

func (s *pcq) GetWithdrawalsByUserIDandStatus(ctx context.Context, userID string, status []string) (*models.WithdrawalStatusStat, error) {
	resp := &models.WithdrawalStatusStat{}
	type respStr struct {
		Status string `json:"status"`
		Amount int    `json:"amount"`
	}
	respStrVal := []respStr{}

	rows := s.db.QueryRowxContext(ctx, "SELECT status, sum(amount) FROM withdrawal WHERE user_id = $1  and status in ($2) GROUP BY user_id, status", userID, pq.Array(status))
	err := rows.Scan(&respStrVal)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return resp, nil
		}
		return nil, err
	}
	for _, v := range respStrVal {
		switch v.Status {
		case "refund":
			resp.Refund = v.Amount
		case "done":
			resp.Done = v.Amount
		case "pending":
			resp.Pending = v.Amount
		case "rejected":
			resp.Rejected = v.Amount
		}
	}
	return resp, nil
}

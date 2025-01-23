package storage

import (
	"bot/internal/apperror"
	"bot/internal/models"
	"context"
	"database/sql"
	"strings"

	"github.com/pkg/errors"

	"github.com/jmoiron/sqlx"
)

var txKey string

func (s *pcq) GetWithdrawalsByUserIDLast(ctx context.Context, userID string) (*models.Withdrawal, error) {
	withdrawals := models.Withdrawal{}
	rows := s.db.QueryRowContext(ctx, "SELECT id, client_id, value, status, created_at, updated_at, updated_by FROM withdrawals WHERE client_id = $1 order by created_at desc limit 1", userID)
	err := rows.Scan(&withdrawals.ID, &withdrawals.ClientID, &withdrawals.Amount, &withdrawals.Status, &withdrawals.CreatedAt, &withdrawals.UpdatedAt, &withdrawals.UpdatedBy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &withdrawals, nil
}

func (s *pcq) GetWithdrawalsByUserIDAndStatus(ctx context.Context, userID string, status []string) (*models.Withdrawal, error) {
	withdrawals := models.Withdrawal{}
	query, args, err := sqlx.In(`SELECT id, client_id, value, status, phone_number, e_wallet, created_at, updated_at, updated_by 
								FROM withdrawals WHERE client_id = ? and status in (?) order by created_at desc 
								limit 1`, userID, status)
	if err != nil {
		return nil, err
	}
	query = s.db.Rebind(query)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		err = rows.Scan(
			&withdrawals.ID,
			&withdrawals.ClientID,
			&withdrawals.Amount,
			&withdrawals.Status,
			&withdrawals.PhoneNumber,
			&withdrawals.EWallet,
			&withdrawals.CreatedAt,
			&withdrawals.UpdatedAt,
			&withdrawals.UpdatedBy)
		if err != nil {
			return nil, err
		}
	}

	return &withdrawals, nil
}

func (s *pcq) CreateWithdrawals(ctx context.Context, userID string, value int, eWallet string) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Commit()
	ctx = context.WithValue(ctx, txKey, tx)
	stat, err := s.GetWithdrawalsStatByUserIDAndStatus(ctx, userID, []string{"done", "pending"})
	if err != nil {
		return err
	}
	if stat.Done != 0 {
		return errors.Wrap(apperror.ErrWithdrawalAlreadyExists, "withdrawal already exists")
	}
	if stat.Pending != 0 {
		_, err := tx.ExecContext(ctx, "UPDATE withdrawals SET e_wallet = $1, updated_at = now() WHERE client_id = $2 and status = 'pending'", eWallet, userID)
		return err
	}

	_, err = tx.ExecContext(ctx, "INSERT INTO withdrawals (client_id, value, e_wallet, status, created_at) VALUES($1, $2, $3, 'pending', now())", userID, value, eWallet)
	if err != nil {
		return err
	}
	return nil
}

func (s *pcq) GetWithdrawalsStatByUserIDAndStatus(ctx context.Context, userID string, status []string) (*models.WithdrawalStatusStat, error) {
	resp := &models.WithdrawalStatusStat{}
	type respStr struct {
		Status string `json:"status"`
		Value  int    `json:"value"`
	}
	txVal := ctx.Value(txKey)
	var tx *sqlx.Tx
	if txVal == nil || txVal.(*sqlx.Tx) == nil {
		tx, _ = s.db.BeginTxx(ctx, nil)
		defer tx.Commit()
	} else {
		tx = txVal.(*sqlx.Tx)
	}
	query, args, err := sqlx.In("SELECT status, sum(value) FROM withdrawals WHERE client_id = ? and status in (?) GROUP BY client_id, status", userID, status)
	if err != nil {
		return nil, err
	}
	query = tx.Rebind(query)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return resp, nil
		}
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var respStrVal respStr
		err = rows.Scan(&respStrVal.Status, &respStrVal.Value)
		if err != nil {
			return nil, err
		}
		switch respStrVal.Status {
		case "refund":
			resp.Refund = respStrVal.Value
		case "done":
			resp.Done = respStrVal.Value
		case "pending":
			resp.Pending = respStrVal.Value
		case "rejected":
			resp.Rejected = respStrVal.Value
		}
	}
	return resp, nil
}

func (s *pcq) UpdateWithdrawalPhone(ctx context.Context, userID string, phoneNumber string) error {
	phoneNumber = strings.TrimLeft(phoneNumber, "+")
	_, err := s.db.ExecContext(ctx, "UPDATE withdrawals SET phone_number = $1, updated_at = now() WHERE client_id = $2 and status = 'pending';", phoneNumber, userID)
	if err != nil {
		return err
	}
	return nil
}

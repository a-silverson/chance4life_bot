package models

import "time"

//go:generate mockgen -destination=mock_db.go -package=models -source=models.go Db
type User struct {
	ID          int64   `db:"id" json:"id"`
	TgID        int64   `db:"telegram_id" json:"telegram_id"`
	FirstName   string  `db:"first_name" json:"first_name"`
	LastName    string  `db:"last_name" json:"last_name"`
	Username    string  `db:"username" json:"username"`
	Profession  string  `db:"profession" json:"profession"`
	FullName    string  `db:"full_name" json:"full_name"`
	PhoneNumber string  `db:"phone_number" json:"phone_number"`
	Status      *string `db:"status" json:"status"`
	CreatedAt   string  `db:"created_at" json:"created_at"`
	UpdatedAt   string  `db:"updated_at" json:"updated_at"`
}

type Withdrawal struct {
	ID           string    `db:"id" json:"id"`
	ClientID     string    `db:"client_id" json:"client_id"`
	Value        int       `db:"value" json:"value"`
	Status       string    `db:"status" json:"status"`
	PhoneNumber  string    `db:"phone_number" json:"phone_number"`
	EWallet      string    `db:"e_wallet" json:"e_wallet"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedBy    *string   `db:"updated_by" json:"updated_by"`
	DecisionDate *string   `db:"decision_date" json:"decision_date"`
	ClosedDate   *string   `db:"closed_date" json:"closed_date"`
}

type WithdrawalStatusStat struct {
	Refund   int `json:"refund"`
	Done     int `json:"done"`
	Pending  int `json:"pending"`
	Rejected int `json:"rejected"`
}

type SupportTopic struct {
	ID     uint64 `db:"id" json:"id"`
	UserID uint64 `db:"user_id" json:"user_id"`
}

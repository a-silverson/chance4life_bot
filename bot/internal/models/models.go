package models

import "time"

//go:generate mockgen -destination=mock_db.go -package=models -source=models.go Db
type User struct {
	ID          string `db:"id" json:"id"`
	TgID        int64  `db:"telegram_id" json:"telegram_id"`
	FirstName   string `db:"first_name" json:"first_name"`
	LastName    string `db:"last_name" json:"last_name"`
	Username    string `db:"username" json:"username"`
	Profession  string `db:"profession" json:"profession"`
	FullName    string `db:"full_name" json:"full_name"`
	PhoneNumber string `db:"phone_number" json:"phone_number"`
	Status      string `db:"status" json:"status"`
	CreatedAt   string `db:"created_at" json:"created_at"`
	UpdatedAt   string `db:"updated_at" json:"updated_at"`
}

type Withdrawal struct {
	ID        string    `db:"id" json:"id"`
	TgID      string    `db:"user_id" json:"user_id"`
	Amount    int       `db:"amount" json:"amount"`
	Status    string    `db:"status" json:"status"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedBy string    `db:"updated_by" json:"updated_by"`
}

type WithdrawalStatusStat struct {
	Refund   int `json:"refund"`
	Done     int `json:"done"`
	Pending  int `json:"pending"`
	Rejected int `json:"rejected"`
}

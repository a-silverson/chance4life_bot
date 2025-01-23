package models

type Users struct {
	ID                   int     `json:"id" db:"id"`
	PhoneNumber          string  `json:"phone_number" db:"phone_number"`
	FirstName            string  `json:"first_name" db:"first_name"`
	LastName             *string `json:"last_name,omitempty" db:"last_name"`
	FullName             string  `json:"full_name" db:"full_name"`
	Username             *string `json:"username,omitempty" db:"username"`
	TelegramID           string  `json:"telegram_id" db:"telegram_id"`
	Balance              int     `json:"balance" db:"balance"`
	WithdrawalsStatus    *string `json:"withdrawals_status" db:"withdrawals_status"`
	WithdrawalsUpdatedAt *string `json:"withdrawals_updated_at" db:"withdrawals_updated_at"`
	Debt                 int     `json:"debt" db:"debt_days"`
}

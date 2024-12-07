package models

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

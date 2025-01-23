package storage

import (
	"bot/internal/models"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type pcq struct {
	db *sqlx.DB
}

type Config struct {
	Host    string
	Port    string
	User    string
	Pass    string
	Dbname  string
	Sslmode string
}

func NewPCQ(c Config) (*pcq, error) {
	connStr := "host=" + c.Host + " port=" + c.Port + " user=" + c.User + " password=" + c.Pass + " dbname=" + c.Dbname + " sslmode=" + c.Sslmode
	db, err := sqlx.Connect("postgres", connStr)
	if err != nil {
		return nil, err
	}
	return &pcq{
		db: db,
	}, err
}

func (p *pcq) Close() {
	p.db.Close()
}

func (p *pcq) GetUserByTgId(tgId int64) (*models.User, error) {
	user := models.User{}
	err := p.db.Get(&user, "SELECT * FROM users WHERE telegram_id = $1", tgId)
	if err != nil {
		pqErr, ok := err.(*pq.Error)
		if ok && pqErr.Code == "P0002" {
			return nil, nil
		}
		return nil, err
	}
	return &user, err
}

func (p *pcq) CreateUser(user *models.User) (*models.User, error) {
	_, err := p.db.NamedExec(`
		INSERT INTO users 
					(telegram_id,   first_name,  last_name,  username,  profession,  full_name,  phone_number) 
			VALUES  (:telegram_id, :first_name, :last_name, :username, :profession, :full_name, :phone_number)`, user)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return p.GetUserByTgId(user.TgID)
		}
		return nil, err
	}
	return user, err
}

func (p *pcq) UpdateUser(user *models.User) error {
	_, err := p.db.NamedExec(`UPDATE user SET 
			first_name = :first_name, 
			last_name = :last_name, 
			username = :username, 
			profession = :profession, 
			full_name = :full_name, 
			phone_number = :phone_number,
			status = :status,
			created_at = :created_at
			WHERE telegram_id = :telegram_id`, user)
	return err
}

func (p *pcq) DeleteUser(tgId int64) error {
	_, err := p.db.Exec("DELETE FROM user WHERE telegram_id = $1", tgId)
	return err
}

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

func (p *pcq) UploadDriverLicense(userID string, pic []byte) error {
	_, err := p.db.Exec("INSERT INTO driver_license (user_id, image) VALUES ($1, $2)", userID, pic)
	return err
}

func (p *pcq) UploadIncomeScreenshot(userID string, company string, pic []byte) error {
	_, err := p.db.Exec("INSERT INTO income_screenshot (user_id, company, image) VALUES ($1, $2)", userID, company, pic)
	return err
}

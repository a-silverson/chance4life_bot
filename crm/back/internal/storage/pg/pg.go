package pg

import (
	"crm/internal/models"
	_ "embed"

	_ "github.com/lib/pq"

	"github.com/jmoiron/sqlx"
)

//go:embed templates/users.sql
var usersQuery string

type pg struct {
	DB *sqlx.DB
}

type Creds struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Dbname   string `json:"dbname"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func New(creds Creds) (*pg, error) {
	// postgresConnStr := "postgres://" + creds.Username + ":" + creds.Password + "@" + creds.Host + ":" + creds.Port + "/" + creds.Dbname + "?sslmode=disable"
	postgresConnStr := "postgres://andy:12345678@77.105.185.201:5432/legacy?sslmode=disable"
	p, err := sqlx.Connect("postgres", postgresConnStr)
	if err != nil {
		return nil, err
	}
	err = p.Ping()
	if err != nil {
		return nil, err
	}
	return &pg{DB: p}, nil
}

func (p *pg) GetUsers() ([]models.Users, error) {
	users := []models.Users{}
	err := p.DB.Select(&users, usersQuery)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (p *pg) Close() error {
	return p.DB.Close()
}

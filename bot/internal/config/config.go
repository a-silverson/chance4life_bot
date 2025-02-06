package config

type Config struct {
	TelegramToken string
	SupportBot    string
	SupportGroup  int64
	PG_DB         string
	PG_Host       string
	PG_Port       string
	PG_User       string
	PG_Password   string
}

func NewConfig() *Config {
	return &Config{
		TelegramToken: "567293979:AAFLb0nNx9dZti48qAJ-Oqxi08RqXL-sGZA",
		SupportBot:    "8134402219:AAEutpTjE6Lf1a72pb4JAeS8AdXwKpAUkvw",
		SupportGroup:  -1002404473460,
		// SupportGroup: -1002367322884,
		PG_DB:       "legacy",
		PG_Host:     "77.105.185.201",
		PG_Port:     "5432",
		PG_User:     "andy",
		PG_Password: "12345678",
	}
}

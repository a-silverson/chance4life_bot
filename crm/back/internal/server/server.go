package server

import (
	"log"
	"net/http"
)

type server struct {
	h Handlers
}

func New(h Handlers) *server {
	return &server{
		h: h,
	}

}

func (s *server) Start() error {

	http.Handle("POST /api/login", s.h.NewLoginHandler())
	http.Handle("GET /users", s.h.NewUser())
	http.Handle("GET /login", s.h.NewLoginUIHandler())
	http.Handle("GET /login/telegram/callback", s.h.NewTelegramCallbackHandler())

	certFile := "assets/cert/fullchain.pem"
	keyFile := "assets/cert/privkey.pem"

	// Запуск HTTPS сервера
	log.Println("Starting HTTPS server on :443")
	err := http.ListenAndServeTLS(":443", certFile, keyFile, nil)
	if err != nil {
		log.Fatalf("Error starting server: %s", err)
	}

	// log.Println("Server started at :8080")
	// log.Fatal(http.ListenAndServe(":8080", nil))
	return nil
}

package server

import "net/http"

type Handlers interface {
	NewLoginHandler() http.Handler
	NewTelegramCallbackHandler() http.Handler
	NewUser() http.Handler
	NewLoginUIHandler() http.Handler
}

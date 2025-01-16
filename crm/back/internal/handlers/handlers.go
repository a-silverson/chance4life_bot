package handlers

import (
	"crm/internal/handlers/ui"
	"net/http"
)

type handlers struct {
	s Services
}

func New(s Services) *handlers {
	return &handlers{
		s: s,
	}
}

func (h *handlers) NewLoginHandler() http.Handler {
	return loginHandler{}
}

func (h *handlers) NewUser() http.Handler {
	return ui.NewUsersHandlers(h.s)
}

func (h *handlers) NewLoginUIHandler() http.Handler {
	return ui.NewLoginUIHandler()
}

func (h *handlers) NewTelegramCallbackHandler() http.Handler {
	return telegramLoginHandler{}
}

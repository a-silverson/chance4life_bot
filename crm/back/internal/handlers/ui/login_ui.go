package ui

import (
	_ "embed"
	"net/http"
)

//go:embed templates/login.html
var htmlFormLogin string

type loginUIHandler struct {
}

func NewLoginUIHandler() loginUIHandler {
	return loginUIHandler{}
}

func (h loginUIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(htmlFormLogin))
}

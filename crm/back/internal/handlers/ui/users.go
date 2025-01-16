package ui

import (
	"crm/internal/iam"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

//go:embed templates/users.html
var usersHTML string

type usersHandler struct {
	s     Services
	templ *template.Template
}

func NewUsersHandlers(s Services) usersHandler {
	template := template.Must(template.New("users").Parse(usersHTML))
	return usersHandler{
		s:     s,
		templ: template,
	}
}

func (h usersHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	l := r.Cookies()
	for i := range l {
		fmt.Println(l[i].Name, l[i].Value)
	}
	tokenCookie, err := r.Cookie("token")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	// Cookie data
	token, err := base64.StdEncoding.DecodeString(tokenCookie.Value)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	err = iam.VerifyToken(string(token))
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	resp, err := h.s.GetUsers()
	for i := range resp {
		withdrawalsUpdatedAt := ""
		if resp[i].WithdrawalsUpdatedAt != nil {
			withdrawalsUpdatedAt = *resp[i].WithdrawalsUpdatedAt
		}
		withdrawalsUpdatedAt = strings.Split(withdrawalsUpdatedAt, "T")[0]
		resp[i].WithdrawalsUpdatedAt = &withdrawalsUpdatedAt
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = h.templ.Execute(w, resp)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusOK)

}

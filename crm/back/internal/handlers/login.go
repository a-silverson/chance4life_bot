package handlers

import (
	"crm/internal/iam"
	"encoding/base64"
	"fmt"
	"net/http"
)

type loginHandler struct {
	s Services
}

// func NewLoginHandler() loginHandler {
// 	return loginHandler{}
// }

type LoginBody struct {
	Username string `json:"uname"`
	Password string `json:"password"`
}

func (h loginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	// handle form data
	err := r.ParseForm()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	uname := r.Form.Get("uname")
	password := r.Form.Get("password")
	err = loginValidation(LoginBody{Username: uname, Password: password})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Println(uname, password)
	if uname != "admin" || password != "admin" {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	token, err := iam.CreateToken(uname)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:   "token",
		Value:  base64.StdEncoding.EncodeToString([]byte(token)),
		MaxAge: 3600 * 24,
		Path:   "/",
	})

	http.Redirect(w, r, "/users", http.StatusSeeOther)
}

func loginValidation(req LoginBody) error {
	if req.Username == "" {
		return fmt.Errorf("empty email")
	}
	if req.Password == "" {
		return fmt.Errorf("empty password")
	}
	return nil
}

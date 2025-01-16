package handlers

import (
	"crm/internal/iam"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"
)

type authStruct struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	PhotoURL  string `json:"photo_url"`
	AuthDate  string `json:"auth_date"`
	Hash      string `json:"hash"`
}

const BOT_TOKEN = "8134402219:AAGCvpKh-k_26Qsdnej-93XIh2bFkf2YDGo"

func (a authStruct) checkTelegramAuthorization(authData map[string][]string) (map[string][]string, error) {
	// Extract and remove the hash from the authData
	checkHash, ok := authData["hash"]
	if !ok {
		return nil, errors.New("hash not found in authData")
	}
	delete(authData, "hash")

	// Build the data check array
	dataCheckArr := make([]string, 0, len(authData))
	for key, value := range authData {
		dataCheckArr = append(dataCheckArr, key+"="+value[0])
	}

	// Sort the array
	sort.Strings(dataCheckArr)

	// Create the data check string
	dataCheckString := ""
	for i, item := range dataCheckArr {
		if i > 0 {
			dataCheckString += "\n"
		}
		dataCheckString += item
	}

	// Compute the secret key and hash
	secretKey := sha256.Sum256([]byte(BOT_TOKEN))
	h := hmac.New(sha256.New, secretKey[:])
	h.Write([]byte(dataCheckString))
	hash := hex.EncodeToString(h.Sum(nil))

	// Compare the computed hash with the provided hash
	if hash != checkHash[0] {
		return nil, fmt.Errorf("data is NOT from Telegram, check hash: %s, %s", hash, checkHash[0])
	}

	// Check if the auth_date is outdated
	authDateStr, ok := authData["auth_date"]
	if !ok {
		return nil, errors.New("auth_date not found in authData")
	}
	authDate, err := strconv.Atoi(authDateStr[0])
	if err != nil {
		return nil, errors.New("invalid auth_date format")
	}
	if int(time.Now().Unix())-authDate > 86400 {
		return nil, errors.New("data is outdated")
	}

	// Return the validated authData
	return authData, nil
}

func (a authStruct) Marshal() []byte {
	b, _ := json.Marshal(a)
	return b
}

type telegramLoginHandler struct {
	s Services
}

var whiteListTelegramID = map[string]struct{}{"21903117": struct{}{}, "132604921": struct{}{}, "68463790": struct{}{}, "5303449083": struct{}{}, "5576427539": struct{}{}}

func (h telegramLoginHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	s := authStruct{}
	queryVals := r.URL.Query()
	s.ID = queryVals.Get("id")
	if _, ok := whiteListTelegramID[s.ID]; !ok {
		http.Error(w, "You are not allowed to login", http.StatusUnauthorized)
		return
	}
	s.FirstName = queryVals.Get("first_name")
	s.LastName = queryVals.Get("last_name")
	s.Username = queryVals.Get("username")
	s.PhotoURL = queryVals.Get("photo_url")
	s.AuthDate = queryVals.Get("auth_date")
	s.Hash = queryVals.Get("hash")
	_, err := s.checkTelegramAuthorization(r.URL.Query())
	if err != nil {
		w.Write([]byte(err.Error()))
		return
	}

	token, err := iam.CreateToken(s.ID)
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

	http.SetCookie(w, &http.Cookie{
		Name:   "tg_user",
		Value:  base64.StdEncoding.EncodeToString(s.Marshal()),
		MaxAge: 3600 * 24,
		Path:   "/",
	})

	http.Redirect(w, r, "/users", http.StatusSeeOther)
}

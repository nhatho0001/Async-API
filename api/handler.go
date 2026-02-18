package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"gorm.io/gorm"
)

type SignUp struct {
	Email    string `json:"Email"`
	Password string `json:"Password"`
}

func (s *SignUp) ValidateValue() bool {
	if s.Email == "" || s.Password == "" {
		return false
	}
	return true
}

func (a *ServerAPI) SignUp(w http.ResponseWriter, res *http.Request) {
	user_info, err := Decode[*SignUp](res)
	if err != nil {
		slog.Info(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := res.Context()
	user_exist, err := a.UserStore.ByEmail(ctx, user_info.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		slog.Error(err.Error())
		http.Error(w, "Server Error", http.StatusInternalServerError)
		return
	}

	if user_exist != nil {
		slog.Error("Email is exist!")
		http.Error(w, "Email is exist", http.StatusConflict)
		return
	}

	user, err := a.UserStore.CreateUser(ctx, user_info.Email, user_info.Password)
	if err != nil {
		slog.Info("Info user is not write to database")
		http.Error(w, "Sorry ! Data is not save", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(user)
}

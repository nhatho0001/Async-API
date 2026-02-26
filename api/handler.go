package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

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

type SignInRequest struct {
	Email    string `json:"Email"`
	Password string `json:"Password"`
}

func (s *SignInRequest) ValidateValue() bool {
	if s.Email == "" || s.Password == "" {
		return false
	}
	return true
}

type ResponseSignIn struct {
	StatusAccess bool   `json:"StatusAccess"`
	Email        string `json:"Email"`
	AccesToken   string `json:"AccesToken"`
	RefreshToken string `json:"RefreshToken"`
}

func (a *ServerAPI) SignIn() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		signin_info, err := Decode[*SignInRequest](req)
		if err != nil {
			slog.Info(err.Error())
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		user, err := a.UserStore.ByEmail(req.Context(), signin_info.Email)

		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Error("Server error!")
			http.Error(w, "Server error!", http.StatusInternalServerError)
			return
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Error("Email not found")
			http.Error(w, "Email not found", http.StatusNotFound)
			return
		}

		if !user.CheckPasswordHash(signin_info.Password, user.HashedPassword) {
			Encoding[ResponseSignIn](ResponseSignIn{StatusAccess: false}, w, http.StatusBadRequest)
			return
		}

		tokenPair, err := a.jwtManage.GenerateJWT(strconv.FormatUint(uint64(user.Id), 10))
		if err != nil {
			http.Error(w, "Failt Generate Token", http.StatusNotFound)
			return
		}
		_, err = a.RefreshTokenStore.DeleteUserToken(req.Context(), user.Id)
		if err != nil {
			http.Error(w, "Failt when clean Refresh Token!", http.StatusInternalServerError)
			return
		}
		_, err = a.RefreshTokenStore.Create(req.Context(), tokenPair.RefreshToken, user.Id)
		if err != nil {
			slog.Info("error : %v", err)
			http.Error(w, "Failt Store Token to DataBase", http.StatusInternalServerError)
			return
		}

		Encoding[ResponseSignIn](ResponseSignIn{
			StatusAccess: true,
			AccesToken:   tokenPair.AcessToken.Raw,
			RefreshToken: tokenPair.RefreshToken.Raw,
		}, w, http.StatusOK)

	})

}

func (a *ServerAPI) SignUp() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, res *http.Request) {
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
	})

}

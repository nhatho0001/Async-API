package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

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

type RefreshTokenResponse struct {
	RefreshToken string `json:"refresh_token"`
}

func (r *RefreshTokenResponse) ValidateValue() bool {
	if r.RefreshToken == "" {
		return false
	}
	return true
}

func (s *ServerAPI) RefreshTokenAccess() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, err := Decode[*RefreshTokenResponse](r)
		if err != nil {
			http.Error(w, "Decode request is fiald!", http.StatusInternalServerError)
			return
		}

		refreshd_token, err := s.jwtManage.Parse(req.RefreshToken)
		if err != nil {
			http.Error(w, "Parse Token is Faild!", http.StatusInternalServerError)
			return
		}

		uid, err := refreshd_token.Claims.GetSubject()
		if err != nil {
			slog.Error("Error : %v", err)
			http.Error(w, "Token error!", http.StatusInternalServerError)
			return
		}
		uint_uid, err := strconv.ParseUint(uid, 10, 64)
		if err != nil {
			slog.Info("Data Uid is not Parse to uint")
			http.Error(w, "Token error!", http.StatusInternalServerError)
			return
		}

		expire_time, err := refreshd_token.Claims.GetExpirationTime()
		if err != nil {
			slog.Error("Error : %v", err)
			http.Error(w, "Token error!", http.StatusInternalServerError)
			return
		}
		currentTime := time.Now()
		if currentTime.After(expire_time.Time) {
			http.Error(w, "Forbiden", http.StatusForbidden)
			return
		}
		if _, err := s.RefreshTokenStore.ByTokenAndUid(r.Context(), uint(uint_uid), refreshd_token); err != nil {
			slog.Info("Refresh Token or User is not match")
			http.Error(w, "Forbiden", http.StatusForbidden)
			return
		}
		if _, err := s.RefreshTokenStore.DeleteUserToken(r.Context(), uint(uint_uid)); err != nil {
			slog.Info("Delete Token is faild!")
			http.Error(w, "Server Error", http.StatusInternalServerError)
			return
		}

		new_pair_token, err := s.jwtManage.GenerateJWT(uid)
		if err != nil {
			slog.Info("Create new token faild!")
			http.Error(w, "Server Error", http.StatusInternalServerError)
			return
		}

		if _, err := s.RefreshTokenStore.Create(r.Context(), new_pair_token.RefreshToken, uint(uint_uid)); err != nil {
			slog.Info("Store Token is Faild!")
			http.Error(w, "Server Error", http.StatusInternalServerError)
			return
		}

		Encoding(new_pair_token, w, http.StatusOK)

	})
}

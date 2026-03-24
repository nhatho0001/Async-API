package api

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/manager/async_api/store"
)

type ResponseHander struct {
	Handler http.Handler
}

func (respon ResponseHander) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	respon.Handler.ServeHTTP(w, r)
}

func NewUserContext(ctx context.Context, user *store.User) context.Context {
	return context.WithValue(ctx, "user", user)
}

func NewAuthMiddleware(jwt_manage *JwtManage, user_store *store.UserStore) func(h http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			url := r.URL.Path
			if strings.HasPrefix(url, "/auth") {
				return
			}
			access_token := r.Header.Get("Authorization")
			parseToken, err := jwt_manage.Parse(access_token)
			if err != nil {
				http.Error(w, "Not paese accesstoken !", http.StatusForbidden)
				return
			}
			uuid, err := parseToken.Claims.GetSubject()
			if err != nil {
				http.Error(w, "Parse Token is not get data neccessary !", http.StatusForbidden)
				return
			}
			uint64Val, err := strconv.ParseUint(uuid, 10, 64)
			if err != nil {
				http.Error(w, "Parse Token uuid is unexpect !", http.StatusForbidden)
				return
			}
			expire_date, err := parseToken.Claims.GetExpirationTime()
			if err != nil {
				http.Error(w, "Parse Token is not get data neccessary !", http.StatusForbidden)
				return
			}
			currentTime := time.Now()
			if currentTime.After(expire_date.Time) {
				http.Error(w, "The item has expired (current time is after expiration).", http.StatusForbidden)
				return
			}
			current_user, err := user_store.ById(r.Context(), strconv.FormatUint(uint64Val, 10))
			if err != nil {
				slog.Error("Failed to get user by id")
				http.Error(w, "Account not found", http.StatusNotFound)
				return
			}

			if !jwt_manage.IsAccesToken(parseToken) {
				slog.Error("Token is not access token!")
				http.Error(w, "Forbiden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r.WithContext(NewUserContext(r.Context(), current_user)))
		})
	}
}

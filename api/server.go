package api

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/manager/async_api/config"
	"github.com/manager/async_api/store"
	"gorm.io/gorm"
)

type ServerAPI struct {
	cfg               *config.Config
	UserStore         *store.UserStore
	jwtManage         *JwtManage
	RefreshTokenStore *store.RefeshTokenStore
}

func New(cfg *config.Config, db *gorm.DB) *ServerAPI {
	return &ServerAPI{cfg: cfg, UserStore: store.New(db), jwtManage: NewJwtManage(cfg), RefreshTokenStore: store.NewRefreshTokenStore(db)}
}

func (s *ServerAPI) ping(res http.ResponseWriter, req *http.Request) {
	jwt_manage := NewJwtManage(s.cfg)
	token_info, err := jwt_manage.GenerateJWT("1")
	if err != nil {
		fmt.Printf("Error")
	}
	accessToken, err := jwt_manage.Parse(token_info.AcessToken.Raw)
	fmt.Println(accessToken.Claims.GetExpirationTime())
}

func (s *ServerAPI) Start(ctx context.Context) error {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", s.ping)
	mux.HandleFunc("POST /sign-up", s.SignUp)
	mux.HandleFunc("POST /sign-in", s.SignIn)
	server := http.Server{
		Addr:           net.JoinHostPort(s.cfg.HOST, s.cfg.PORT),
		Handler:        mux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	go func() {
		slog.Info("Start server with Port : %v", server.Addr)
		if err := server.ListenAndServe(); err != nil {
			slog.Error("Api serve to Listen and server! %v", err)
		}
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx := context.Background()
		shutdownCtx, cancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "error shutting down http server: %s\n", err)
		}
	}()
	wg.Wait()
	return nil
}

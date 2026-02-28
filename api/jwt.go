package api

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/manager/async_api/config"
)

var signingMethod = jwt.SigningMethodHS256

type JwtManage struct {
	cfg *config.Config
}
type TokenPair struct {
	AcessToken   *jwt.Token
	RefreshToken *jwt.Token
}

type CustomClaims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func NewJwtManage(cfg *config.Config) *JwtManage {
	return &JwtManage{
		cfg: cfg,
	}
}

func (j *JwtManage) Parse(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(j.cfg.JWT_SECRET), nil
	}, jwt.WithValidMethods([]string{signingMethod.Alg()}))
	if err != nil {
		return nil, fmt.Errorf("Parse JWT error : %w", err)
	}
	return token, nil
}

func (j *JwtManage) IsAccesToken(token *jwt.Token) bool {
	accesToken, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	if accesToken["token_type"] == "access" {
		return true
	}
	return false
}

func (j *JwtManage) GenerateJWT(uid string) (*TokenPair, error) {
	issue := "https://" + j.cfg.HOST + ":" + j.cfg.PORT
	claims := CustomClaims{
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    issue,
			Subject:   uid,
		},
	}
	jwtAccessToken := jwt.NewWithClaims(signingMethod, claims)
	var err error
	key := []byte(j.cfg.JWT_SECRET)
	jwtAccessToken.Raw, err = jwtAccessToken.SignedString(key)

	if err != nil {
		return nil, fmt.Errorf("Error generate Access Token :  %v", err)
	}

	claims_referch := CustomClaims{
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    issue,
			Subject:   uid,
		},
	}
	jwtRefreshToken := jwt.NewWithClaims(signingMethod, claims_referch)
	jwtRefreshToken.Raw, err = jwtRefreshToken.SignedString(key)

	if err != nil {
		return nil, fmt.Errorf("Error generate Refresh Token :  %v", err)
	}

	return &TokenPair{
		AcessToken:   jwtAccessToken,
		RefreshToken: jwtRefreshToken,
	}, nil

}

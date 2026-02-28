package store

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type RefeshTokenStore struct {
	db *gorm.DB
}

func NewRefreshTokenStore(db *gorm.DB) *RefeshTokenStore {
	return &RefeshTokenStore{
		db: db,
	}
}
func (rs *RefeshTokenStore) getBase64FromHashToken(token *jwt.Token) (string, error) {
	h := sha256.New()
	h.Write([]byte(token.Raw))
	hashToken := h.Sum(nil)
	hash_refresh_token, err := bcrypt.GenerateFromPassword(hashToken, bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("Hash token is faild! \n Error : %s", err)
	}
	base64RefreshToken := base64.StdEncoding.EncodeToString([]byte(hash_refresh_token))
	return base64RefreshToken, nil
}
func (rs *RefeshTokenStore) ByTokenAndUid(ctx context.Context, uid uint, token *jwt.Token) (*RefreshTokens, error) {
	hash := sha256.Sum256([]byte(token.Raw))

	// var tokens []RefreshTokens
	tokens, err := gorm.G[RefreshTokens](rs.db).Where("user_id = ?", uid).Find(ctx)

	if err != nil {
		return nil, err
	}

	for _, t := range tokens {
		stored, _ := base64.StdEncoding.DecodeString(t.HashedToken)

		if bcrypt.CompareHashAndPassword(stored, hash[:]) == nil {
			return &t, nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

func (rs *RefeshTokenStore) Create(ctx context.Context, token *jwt.Token, uid uint) (*RefreshTokens, error) {
	hash_refresh_token, err := rs.getBase64FromHashToken(token)
	if err != nil {
		return nil, fmt.Errorf("Hash token is faild! \n Error : %s", err)
	}
	expire_date, err := token.Claims.GetExpirationTime()
	if err != nil {
		return nil, fmt.Errorf("Expire date is faild! Error : %v\n", err)
	}
	RefreshToken := RefreshTokens{
		HashedToken: hash_refresh_token,
		UserId:      uid,
		ExpiresAt:   expire_date.Time,
	}
	err = gorm.G[RefreshTokens](rs.db).Create(ctx, &RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("Create Refresh Token failt : %v\n", err)
	}
	return &RefreshToken, nil
}

func (rs *RefeshTokenStore) DeleteUserToken(ctx context.Context, uid uint) (int, error) {
	rows, err := gorm.G[RefreshTokens](rs.db).Where("user_id = ?", uid).Delete(ctx)
	if err != nil {
		return 0, err
	}
	return rows, nil
}

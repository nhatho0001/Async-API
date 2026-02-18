package store

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserStore struct {
	db *gorm.DB
}

func (u *User) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func New(db *gorm.DB) *UserStore {
	return &UserStore{
		db: db,
	}
}

func (s *UserStore) CreateUser(ctx context.Context, email string, password string) (*User, error) {
	hash_passworld, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("Hash passworld is faild! \n Error : %s", err)
	}
	newUser := User{
		Email:          email,
		HashedPassword: string(hash_passworld),
	}
	err = gorm.G[User](s.db).Create(ctx, &newUser)
	if err != nil {
		return nil, fmt.Errorf("Generate new user is faild ! \n Error : %s", err)
	}
	return &newUser, nil
}

func (s *UserStore) ByEmail(ctx context.Context, email string) (*User, error) {
	user, err := gorm.G[User](s.db).Where("email = ?", email).First(ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserStore) ById(ctx context.Context, id string) (*User, error) {
	user, err := gorm.G[User](s.db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, fmt.Errorf("Get user is fail ! %w", err)
	}
	return &user, nil
}

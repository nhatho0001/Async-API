package store

import (
	"fmt"
	"time"

	"github.com/manager/async_api/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	Id             uint           `gorm:"primaryKey"`
	Email          string         `gorm:"unique;size:320"`
	HashedPassword string         `gorm:"size:96"`
	Tokens         *RefreshTokens `gorm:"foreignKey:UserID"`
	Reports        *Reports       `gorm:"foreignKey:UserID"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

type RefreshTokens struct {
	UserId      uint   `gorm:"primaryKey"`
	User        User   `gorm:"foreignKey:UserID;references:Id;constraint:OnDelete:CASCADE"`
	HashedToken string `gorm:"unique;size:500;primaryKey"`
	CreatedAt   time.Time
	ExpiresAt   time.Time `gorm:"default:CURRENT_TIMESTAMP + interval '1 day'"`
}

type Reports struct {
	UserId              uint `gorm:"primaryKey"`
	User                User `gorm:"foreignKey:UserID;references:Id;constraint:OnDelete:CASCADE"`
	Id                  uint `gorm:"primaryKey"`
	ReportType          string
	OutputFilePath      *string
	DownloadUrl         *string
	DowloadUrlExpiresAt *time.Time
	ErrorMessage        *string
	CreatedAt           *time.Time
	StartedAt           *time.Time
	FaildedAt           *time.Time
	CompleteAt          *time.Time
}

func ConnectDB(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DataBaseURl()), &gorm.Config{})
	db.AutoMigrate(&User{}, &RefreshTokens{}, &Reports{})
	// CreateForeignKey(db)
	if err != nil {
		fmt.Printf("Error connect to DataBase \n *Error : %v \n", err)
		return nil, err
	}
	return db, nil
}

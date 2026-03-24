package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	DB_NAME      string `env:"DB_NAME,required"`
	DB_HOST      string `env:"DB_HOST,required"`
	DB_USER      string `env:"DB_USER,required"`
	DB_PASSWORLD string `env:"DB_PASSWORLD,required"`
	DB_PORT      string `env:"DB_PORT,required"`
	PORT         string `env:"SERVER_PORT"`
	HOST         string `env:"SERVER_HOST"`
	JWT_SECRET   string `env:"JWT_SECRET"`
}

func (cfg Config) DataBaseURl() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai", cfg.DB_HOST, cfg.DB_USER, cfg.DB_PASSWORLD, cfg.DB_NAME, cfg.DB_PORT)
}
func GetConfig() (*Config, error) {
	var cfg Config
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("Godotenv Error : %v", err)
		return nil, err
	}
	if err := env.Parse(&cfg); err != nil {
		fmt.Printf("Eorr :  %v", err)
		return nil, err
	}
	return &cfg, nil
}

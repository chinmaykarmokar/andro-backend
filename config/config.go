package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT string
}

var AppConfig Config

func LoadConfig() {
	_ = godotenv.Load()

	AppConfig = Config{
		PORT: os.Getenv("PORT"),
	}
}

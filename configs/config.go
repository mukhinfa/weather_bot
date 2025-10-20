package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	TG TGConfig
	DB DBConfig
}

type TGConfig struct {
	Token string
}

type DBConfig struct {
	DSN string
}

func LoadConfig() Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file:", err)
	}
	return Config{
		TG: TGConfig{
			Token: os.Getenv("TG_TOKEN"),
		},
		DB: DBConfig{
			DSN: os.Getenv("DSN"),
		},
	}
}

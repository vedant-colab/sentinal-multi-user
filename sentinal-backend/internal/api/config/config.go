package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	RedisAddr string

	PostgresDSN string
}

func InitConfig() error {
	err := godotenv.Load()
	if err != nil {
		return fmt.Errorf("Error loading .env file")
	}
	return nil
}

func LoadConfig() *Config {
	return &Config{
		AppPort: getEnv("APP_PORT", "8080"),

		RedisAddr: getEnv("REDIS_HOST", "localhost") + ":" + getEnv("REDIS_PORT", "6379"),

		PostgresDSN: "host=" + getEnv("POSTGRES_HOST", "localhost") +
			" port=" + getEnv("POSTGRES_PORT", "5432") +
			" user=" + getEnv("POSTGRES_USER", "postgres") +
			" password=" + getEnv("POSTGRES_PASSWORD", "Vedantsql2002") +
			" dbname=" + getEnv("POSTGRES_DB", "Sentinal") +
			" sslmode=disable",
	}
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

package config

import (
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"log"
	"os"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
}

type ServerConfig struct {
	Port string
}

type DatabaseConfig struct {
	DSN string
}

type AuthConfig struct {
	JWTSecret     string
	AdminUsername string
	AdminPassword string
	EncryptionKey string // 32-byte AES key for encrypting API keys
}

var C Config

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, using environment variables")
	}

	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("DB_DSN", "sqlite://coding-plan.db")
	viper.SetDefault("ADMIN_USERNAME", "admin")

	viper.AutomaticEnv()

	C = Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			DSN: getDatabaseDSN(),
		},
		Auth: AuthConfig{
			JWTSecret:     requireEnv("JWT_SECRET"),
			AdminUsername: getEnv("ADMIN_USERNAME", "admin"),
			AdminPassword: requireEnv("ADMIN_PASSWORD"),
			EncryptionKey: requireEnv("ENCRYPTION_KEY"),
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return v
}

func getDatabaseDSN() string {
	if v := os.Getenv("DB_DSN"); v != "" {
		return v
	}
	if v := os.Getenv("DB_PATH"); v != "" {
		return "sqlite://" + v
	}
	return "sqlite://coding-plan.db"
}

package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           int
	DiscordWebhook string
	LinearSecret   string
	AuthSecret     string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using the system environment.")
	}

	port, err := strconv.Atoi(getEnv("PORT", "8080"))
	if err != nil {
		log.Fatal("environment variable PORT cannot be converted to an int")
		return nil
	}

	return &Config{
		Port:           port,
		DiscordWebhook: mustGetEnv("DISCORD_WEBHOOK"),
		LinearSecret:   mustGetEnv("LINEAR_SECRET"),
		AuthSecret:     mustGetEnv("AUTH_SECRET"),
	}

}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func mustGetEnv(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	log.Fatal("missing required environment variable " + key)
	return ""
}

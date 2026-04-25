package config

import "os"

type Config struct {
	Port     string
	RedisURL string
}

func Load() *Config {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // default port if not set
	}

	redisURL := os.Getenv("REDIS_URL")

	if redisURL == "" {
		redisURL = "redis://localhost:6379" // default Redis URL if not set
	}

	return &Config{
		Port:     port,
		RedisURL: redisURL,
	}

}

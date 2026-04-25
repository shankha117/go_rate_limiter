package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {

	os.Unsetenv("PORT")
	os.Unsetenv("REDIS_URL")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Fatalf("Expected default port 8080, got %s", cfg.Port)
	}

	if cfg.RedisURL != "redis://localhost:6379" {
		t.Fatalf("Expected default Redis URL redis://localhost:6379, got %s", cfg.RedisURL)
	}
}

func TestLoadFromEnv(t *testing.T) {

	os.Setenv("PORT", "9090")
	defer os.Unsetenv("PORT")

	os.Setenv("REDIS_URL", "redis://custom-redis:6379")
	defer os.Unsetenv("REDIS_URL")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Fatalf("Expected port 9090, got %s", cfg.Port)
	}

	if cfg.RedisURL != "redis://custom-redis:6379" {
		t.Fatalf("Expected Redis URL redis://custom-redis:6379, got %s", cfg.RedisURL)
	}
}

package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port          string
	DataDir       string
	StaticDir     string
	AdminPassword string
	SessionSecret string
}

func Load() Config {
	loadDotEnv(".env")
	return Config{
		Port:          envOrDefault("PORT", "8080"),
		DataDir:       envOrDefault("DATA_DIR", "./data"),
		StaticDir:     envOrDefault("STATIC_DIR", "../csdtht-web/dist"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		SessionSecret: os.Getenv("SESSION_SECRET"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv reads simple KEY=VALUE lines from .env if present (without overriding existing env vars).
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" && os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

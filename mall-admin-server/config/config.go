package config

import "os"

type Config struct {
	ServerPort string
	DBDsn      string
	JWTSecret  string
}

func Load() *Config {
	return &Config{
		ServerPort: getEnv("SERVER_PORT", ":8080"),
		DBDsn:      getEnv("DB_DSN", "mall_admin.db"),
		JWTSecret:  getEnv("JWT_SECRET", "mall-admin-secret-key"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

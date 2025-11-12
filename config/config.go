package config

import "os"

type Config struct {
    DatabaseURL string
    JWTSecret   string
    ServerPort  string
}

func LoadConfig() *Config {
    return &Config{
        DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:secret@localhost:5432/taskdb?sslmode=disable"),
        JWTSecret:   getEnv("JWT_SECRET", "devsecret"),
        ServerPort:  getEnv("SERVER_PORT", "8080"),
    }
}

func getEnv(key, defaultVal string) string {
    if val, ok := os.LookupEnv(key); ok {
        return val
    }
    return defaultVal
}

package config

import "os"

type Config struct {
	DatabaseURL string
	Port        string
	JWTSecret   string
	RedisAddr   string
}

// Load は環境変数から設定を読み込む
func Load() *Config {
	return &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		RedisAddr:   os.Getenv("REDIS_ADDR"),
	}
}

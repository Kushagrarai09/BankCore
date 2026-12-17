package config

import "os"

type Config struct { Port, DatabaseURL, JWTSecret string }

func Load() Config {
	return Config{
		Port: env("PORT","8080"),
		DatabaseURL: env("DATABASE_URL","postgres://bankcore:bankcore@localhost:5432/bankcore?sslmode=disable"),
		JWTSecret: env("JWT_SECRET","local-development-secret-change-me"),
	}
}
func env(k, fallback string) string { if v:=os.Getenv(k); v!="" { return v }; return fallback }

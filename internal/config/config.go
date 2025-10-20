package config

import (
	"log"
	"os"
)

type Config struct {
	Env               string
	HTTPPort          string
	AWSRegion         string
	CognitoUserPoolID string
	CognitoClientID   string
	CognitoJWKSURL    string
	DbUrl             string //POSTGRES DSN
}

func Load() Config {
	cfg := Config{
		Env:               getEnv("APP_ENV", "Development"),
		HTTPPort:          getEnv("HTTP_PORT", "8080"),
		AWSRegion:         getEnv("AWS_REGION", "us-east-1"),
		CognitoUserPoolID: getEnv("COGNITO_USER_POOL_ID", ""),
		CognitoClientID:   getEnv("COGNITO_CLIENT_ID", ""),
		CognitoJWKSURL:    getEnv("COGNITO_JWKS_URL", ""),
		DbUrl:             getEnv("DATABASE_URL", ""),
	}

	if cfg.CognitoUserPoolID == "" || cfg.CognitoClientID == "" {
		log.Println("[WARN] Missing Cognito envs; sign-in/up will fail until set.")
	}

	return cfg
}

func getEnv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

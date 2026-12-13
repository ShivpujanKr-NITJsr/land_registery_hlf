package config

import "os"

type Config struct {
	Port           string
	DBDSN          string
	InternalAPIKey string
	ProviderName   string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8084"),
		DBDSN:          getEnv("DB_DSN", "payment_user:payment_pass@tcp(localhost:3310)/payment_db?parseTime=true"),
		InternalAPIKey: getEnv("INTERNAL_API_KEY", "internal-service-mesh-key"),
		ProviderName:   getEnv("PAYMENT_PROVIDER", "MOCK_GATEWAY"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

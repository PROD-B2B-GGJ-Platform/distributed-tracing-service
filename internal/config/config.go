package config

import "os"

type Config struct {
	ServerAddress string
	JaegerURL     string
	EnableDebug   bool
}

func Load() *Config {
	return &Config{
		ServerAddress: getEnv("SERVER_ADDRESS", ":8101"),
		JaegerURL:     getEnv("JAEGER_URL", "http://jaeger:16686"),
		EnableDebug:   getEnv("DEBUG", "false") == "true",
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}


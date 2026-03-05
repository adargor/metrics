package config

import "os"

type Config struct {
	Port        string
	StorageType string
	DatabaseURI string
}

func NewConfig() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		StorageType: getEnv("STORAGE_TYPE", "inmemory"),
		DatabaseURI: getEnv("DATABASE_URI", "postgres://user:password@localhost:5432/metrics"),
	}
}

func getEnv(key string, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

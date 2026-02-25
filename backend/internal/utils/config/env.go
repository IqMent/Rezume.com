package utils

import (
	"os"
)

func GetEnvironment(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

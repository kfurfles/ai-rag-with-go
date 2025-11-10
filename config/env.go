package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	PORT                  string
	MINIO_ENDPOINT        string
	MINIO_ACCESS_KEY      string
	MINIO_SECRET_KEY      string
	MINIO_SSL             bool
	GEMINI_API            string
	OLLAMA_BASE_URL       string
	OLLAMA_MODEL          string
	TEMPORAL_ADDRESS      string
	QDRANT_ADDRESS        string
	QDRANT_PORT           int
	QDRANT_API            string
	SITE_SOURCE_BASE_URL  string
	SITE_SOURCE_NAME      string
	SITE_SOURCE_NAMESPACE string
)

// getEnv retrieves an environment variable or panics if not found
func getEnv(name string) string {
	val := os.Getenv(name)
	if val == "" {
		log.Panicf("Environment variable not found: %s", name)
	}
	return val
}

// getEnvOptional retrieves an environment variable with a default value
func getEnvOptional(name, defaultValue string) string {
	val := os.Getenv(name)
	if val == "" {
		return defaultValue
	}
	return val
}

// getEnvBool parses a boolean environment variable
func getEnvBool(name string) bool {
	val := getEnv(name)
	return val == "true" || val == "1" || val == "yes"
}

// getEnvInt parses an integer environment variable
func getEnvInt(name string) int {
	val := getEnv(name)
	n, err := strconv.Atoi(val)
	if err != nil {
		log.Panicf("Environment variable %s cannot be parsed to int: %v", name, err)
	}
	return n
}

func init() {
	// Determine working directory
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal("Cannot get working directory:", err)
	}

	// Try to load .env file from project root
	envPath := filepath.Join(wd, ".env")
	if err := godotenv.Load(envPath); err != nil {
		// If .env doesn't exist, try to load from environment variables directly
		log.Printf("Warning: .env file not found at %s, using environment variables", envPath)
	} else {
		log.Printf("Loaded configuration from %s", envPath)
	}

	// Validate and load configuration
	validateAndLoadConfig()
}

// validateAndLoadConfig loads all configuration and validates required fields
func validateAndLoadConfig() {
	// SERVER
	PORT = getEnv("SERVER_PORT")

	// FILE STORAGE (MinIO)
	MINIO_ENDPOINT = getEnv("MINIO_ENDPOINT")
	MINIO_ACCESS_KEY = getEnv("MINIO_ACCESS_KEY")
	MINIO_SECRET_KEY = getEnv("MINIO_SECRET_KEY")
	MINIO_SSL = getEnvBool("MINIO_SSL")

	// AI PROVIDERS
	GEMINI_API = getEnv("GEMINI_API")
	OLLAMA_BASE_URL = getEnv("OLLAMA_BASE_URL")
	OLLAMA_MODEL = getEnv("OLLAMA_MODEL")

	// TEMPORAL
	TEMPORAL_ADDRESS = getEnv("TEMPORAL_ADDRESS")

	// QDRANT
	QDRANT_ADDRESS = getEnv("QDRANT_HOST")
	QDRANT_PORT = getEnvInt("QDRANT_PORT")
	QDRANT_API = getEnvOptional("QDRANT_API", "")

	// SITE SOURCE
	SITE_SOURCE_BASE_URL = getEnv("SITE_SOURCE_BASE_URL")
	SITE_SOURCE_NAME = getEnv("SITE_SOURCE_NAME")
	SITE_SOURCE_NAMESPACE = getEnvOptional("SITE_SOURCE_NAMESPACE", "scraper")

	// Log loaded configuration (without sensitive data)
	logConfiguration()
}

// logConfiguration logs the loaded configuration (masking sensitive values)
func logConfiguration() {
	log.Println("=== Configuration Loaded ===")
	log.Printf("Server Port: %s", PORT)
	log.Printf("MinIO: %s (SSL: %v)", MINIO_ENDPOINT, MINIO_SSL)
	log.Printf("Gemini API: %s", maskSecret(GEMINI_API))
	log.Printf("Ollama: %s (Model: %s)", OLLAMA_BASE_URL, OLLAMA_MODEL)
	log.Printf("Temporal: %s", TEMPORAL_ADDRESS)
	log.Printf("Qdrant: %s:%d", QDRANT_ADDRESS, QDRANT_PORT)
	log.Printf("Site Source: %s (Namespace: %s)", SITE_SOURCE_NAME, SITE_SOURCE_NAMESPACE)
	log.Println("============================")
}

// maskSecret masks a secret string for logging
func maskSecret(secret string) string {
	if len(secret) <= 8 {
		return "***"
	}
	return fmt.Sprintf("%s...%s", secret[:4], secret[len(secret)-4:])
}

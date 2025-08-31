package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	MongoDbUri          string
	MongoDbDatabaseName string
)

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, loading default environment variables")
	}

	MongoDbUri = getEnv("MONGODB_URI", "")
	MongoDbDatabaseName = getEnv("MONGODB_DATABASE_NAME", "")

	log.Printf("Mongodb URI Exist.")
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

package config

import (
	"fmt"
	"os"
	
	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort     string
	MongoURI       string
	MongoDBName    string
}

func LoadConfig() (*Config, error) {
	// 1. Load environment variables from .env file
	err := godotenv.Load()
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	port := os.Getenv("SERVER_PORT");
	if port == "" {
		port = "8080" // Default port if not set
	}
	mongoURI := os.Getenv("MONGO_URI");
	mongoDBName := os.Getenv("MONGO_DB_NAME");

	if mongoURI == "" || mongoDBName == "" {
		return nil, fmt.Errorf("missing required environment variables: MONGO_URI or MONGO_DB_NAME")
	}

	// 2. Create a Config struct and populate it with values from environment variables
	cfg := &Config{
		ServerPort: port,
		MongoURI:   mongoURI,
		MongoDBName: mongoDBName,
	}

	return cfg, nil
}
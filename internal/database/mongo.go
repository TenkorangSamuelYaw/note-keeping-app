package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"notes-api/internal/config"

)

func ConnectMongoDB(cfg *config.Config) (*mongo.Client, *mongo.Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10 * time.Second) // Set a timeout of 10s for the connection attempt
	defer cancel()
	serverAPIOptions := options.ServerAPI(options.ServerAPIVersion1) // Set the server API version to v1 for compatibility with MongoDB 5.0 and later
	clientOptions := options.Client().ApplyURI(cfg.MongoURI).SetServerAPIOptions(serverAPIOptions) // Apply the server API options to the client options

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create mongo client: %w", err)
	}

	err = client.Ping(ctx, readpref.Primary()) // Ping the primary node to verify the connection using the context with timeout
	if err != nil {
		return nil, nil, fmt.Errorf("failed to ping mongo server: %w", err)
	}
	return client, client.Database(cfg.MongoDBName), nil
}
package handlers

import (
	"context"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func HealthCheckHandler(client *mongo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2 * time.Second) // Set a timeout of 2 seconds for the health check operation
		defer cancel()
		err := client.Ping(ctx, readpref.Primary()) // Ping the primary node to check the health of the MongoDB connection
		if err != nil {
			http.Error(w, "Database unreachable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK")) // Respond with a simple "OK" message to indicate that the service is healthy
	}
}
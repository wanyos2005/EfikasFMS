package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Client is the shared Redis client.
var Client *redis.Client

// Connect initialises and pings the Redis client.
func Connect(addr, password string, db int) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	Client = client
	return client, nil
}

// Stream names used by Redis Streams job queue.
const (
	StreamNotifications = "stream:notifications"
	StreamReports       = "stream:reports"
	StreamAudit         = "stream:audit"
)

// ConsumerGroup names.
const (
	GroupNotifications = "group:notifications"
	GroupReports       = "group:reports"
	GroupAudit         = "group:audit"
)

package cache

import (
	"context"
	"fmt"

	"gin-crud-starter/internal/config"

	"github.com/redis/go-redis/v9"
)

func ConnectRedis(
	ctx context.Context,
	cfg config.Config,
) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	// Redis connects when its first command runs, so Ping checks it now.
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping Redis: %w", err)
	}

	return client, nil
}

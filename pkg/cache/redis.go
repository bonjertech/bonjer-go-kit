package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	redis "github.com/redis/go-redis/v9"
)

func ConnectRedis(cfg *config.Env) (*redis.Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("redis configuration cannot be nil")
	}

	opts := &redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Username:     cfg.RedisUsername,
		Password:     cfg.RedisPassword,
		DB:           cfg.RedisDatabase,
		DialTimeout:  5 * time.Second, // Set connection timeout
		ReadTimeout:  3 * time.Second, // Set read timeout
		WriteTimeout: 3 * time.Second, // Set write timeout
		PoolSize:     10,              // Set connection pool size
		MinIdleConns: 2,               // Set minimum idle connections
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.Ping(ctx).Result(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return client, nil
}

func (pkg *Cache) Close() error {
	if pkg.RedisClient != nil {
		return pkg.RedisClient.Close()
	}
	return nil
}

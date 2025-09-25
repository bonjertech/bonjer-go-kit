package cache

import (
	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	redis "github.com/redis/go-redis/v9"
)

type Cache struct {
	config      *config.Env
	RedisClient *redis.Client
}

func NewCache(cfg *config.Env, redisClient *redis.Client) *Cache {
	return &Cache{
		config:      cfg,
		RedisClient: redisClient,
	}
}

package cache

import (
	"fmt"

	"github.com/bonjertech/bonjer-gokit/pkg/config"
	"github.com/redis/go-redis/v9"
)

func ConnectRedis(cfg *config.Env) (redisClient *redis.Client, err error) {
	redisClient = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Username: cfg.RedisUsername,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDatabase,
	})
	return
}

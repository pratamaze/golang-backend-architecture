package config

import redis "github.com/redis/go-redis/v9"

// NewRedisClient creates a Redis client used by optional cache adapters.
func NewRedisClient(config RedisConfig) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: config.Addr})
}

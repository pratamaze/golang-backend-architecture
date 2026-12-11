package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/pratamaze/golang-backend-architecture/internal/model"
	redis "github.com/redis/go-redis/v9"
)

const redisTimeout = 200 * time.Millisecond

// RedisCache stores article payloads in Redis.
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache creates an article cache backed by Redis.
func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

// GetArticle loads an article from Redis and reports misses explicitly.
func (c *RedisCache) GetArticle(ctx context.Context, id int64) (model.Article, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	payload, err := c.client.Get(ctx, articleCacheKey(id)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return model.Article{}, false, nil
		}
		return model.Article{}, false, fmt.Errorf("get article cache %d: %w", id, err)
	}

	var article model.Article
	if err := json.Unmarshal([]byte(payload), &article); err != nil {
		return model.Article{}, false, fmt.Errorf("decode article cache %d: %w", id, err)
	}

	return article, true, nil
}

// SetArticle writes an article to Redis with the provided TTL.
func (c *RedisCache) SetArticle(ctx context.Context, article model.Article, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	payload, err := json.Marshal(article)
	if err != nil {
		return fmt.Errorf("encode article cache %d: %w", article.ID, err)
	}

	if err := c.client.Set(ctx, articleCacheKey(article.ID), payload, ttl).Err(); err != nil {
		return fmt.Errorf("set article cache %d: %w", article.ID, err)
	}

	return nil
}

// DeleteArticle removes an article cache entry.
func (c *RedisCache) DeleteArticle(ctx context.Context, id int64) error {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	if err := c.client.Del(ctx, articleCacheKey(id)).Err(); err != nil {
		return fmt.Errorf("delete article cache %d: %w", id, err)
	}

	return nil
}

func articleCacheKey(id int64) string {
	return fmt.Sprintf("article:%d", id)
}

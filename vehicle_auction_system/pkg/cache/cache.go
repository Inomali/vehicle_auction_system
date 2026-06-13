package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"vehicle_auction_system/pkg/logger"
)

// Service provides Redis caching operations.
type Service struct {
	client *redis.Client
}

// New creates a new cache service. Returns nil if client is nil.
func New(client *redis.Client) *Service {
	if client == nil {
		return nil
	}
	return &Service{client: client}
}

// Get retrieves a cached value and unmarshals it into dest.
// Returns false if key doesn't exist or Redis is unavailable.
func (s *Service) Get(ctx context.Context, key string, dest interface{}) bool {
	if s == nil || s.client == nil {
		return false
	}

	val, err := s.client.Get(ctx, key).Result()
	if err != nil {
		if err != redis.Nil {
			logger.Log.Warnf("Cache GET error for key %s: %v", key, err)
		}
		return false
	}

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		logger.Log.Warnf("Cache unmarshal error for key %s: %v", key, err)
		return false
	}

	return true
}

// Set stores a value in cache with the given TTL.
func (s *Service) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) {
	if s == nil || s.client == nil {
		return
	}

	data, err := json.Marshal(value)
	if err != nil {
		logger.Log.Warnf("Cache marshal error for key %s: %v", key, err)
		return
	}

	if err := s.client.Set(ctx, key, data, ttl).Err(); err != nil {
		logger.Log.Warnf("Cache SET error for key %s: %v", key, err)
	}
}

// Delete removes one or more keys from cache.
func (s *Service) Delete(ctx context.Context, keys ...string) {
	if s == nil || s.client == nil {
		return
	}

	if err := s.client.Del(ctx, keys...).Err(); err != nil {
		logger.Log.Warnf("Cache DEL error: %v", err)
	}
}

// DeletePattern removes all keys matching a pattern.
func (s *Service) DeletePattern(ctx context.Context, pattern string) {
	if s == nil || s.client == nil {
		return
	}

	iter := s.client.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		s.client.Del(ctx, iter.Val())
	}
}

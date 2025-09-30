package cache

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrCacheMiss is returned when a key is not found
var ErrCacheMiss = errors.New("cache miss")

// CompressionType defines compression strategies
type CompressionType int

const (
	NoCompression CompressionType = iota
	GzipCompression
)

// CacheConfig defines behavior for a cache key group
type CacheConfig struct {
	TTL         time.Duration
	KeyPrefix   string
	Compression CompressionType
}

// CacheManager provides Redis-backed caching
type CacheManager struct {
	client *redis.Client
}

// NewCacheManager creates a new instance
func NewCacheManager(client *redis.Client) *CacheManager {
	return &CacheManager{client: client}
}

// --- CORE OPERATIONS ---

// Set stores a value with config
func (cm *CacheManager) Set(ctx context.Context, key string, value interface{}, config CacheConfig) error {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	data, err := cm.marshal(value, config.Compression)
	if err != nil {
		return fmt.Errorf("cache marshal: %w", err)
	}
	return cm.client.Set(ctx, fullKey, data, config.TTL).Err()
}

// Get retrieves a value
func (cm *CacheManager) Get(ctx context.Context, key string, config CacheConfig, dest interface{}) error {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	data, err := cm.client.Get(ctx, fullKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrCacheMiss
		}
		return fmt.Errorf("cache get: %w", err)
	}
	return cm.unmarshal([]byte(data), dest, config.Compression)
}

// Delete removes a key
func (cm *CacheManager) Delete(ctx context.Context, key string, config CacheConfig) error {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	return cm.client.Del(ctx, fullKey).Err()
}

// Exists checks key existence
func (cm *CacheManager) Exists(ctx context.Context, key string, config CacheConfig) (bool, error) {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	n, err := cm.client.Exists(ctx, fullKey).Result()
	return n > 0, err
}

// --- BATCH OPERATIONS ---

func (cm *CacheManager) SetMultiple(ctx context.Context, items map[string]interface{}, config CacheConfig) error {
	pipe := cm.client.TxPipeline()
	for key, value := range items {
		fullKey := cm.buildKey(config.KeyPrefix, key)
		data, err := cm.marshal(value, config.Compression)
		if err != nil {
			return fmt.Errorf("cache marshal key %s: %w", key, err)
		}
		pipe.Set(ctx, fullKey, data, config.TTL)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (cm *CacheManager) GetMultiple(ctx context.Context, keys []string, config CacheConfig) (map[string]interface{}, error) {
	fullKeys := make([]string, len(keys))
	for i, k := range keys {
		fullKeys[i] = cm.buildKey(config.KeyPrefix, k)
	}

	pipe := cm.client.Pipeline()
	cmds := make([]*redis.StringCmd, len(fullKeys))
	for i, k := range fullKeys {
		cmds[i] = pipe.Get(ctx, k)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("cache pipeline exec: %w", err)
	}

	result := make(map[string]interface{})
	for i, cmd := range cmds {
		if cmd.Err() != nil {
			if !errors.Is(cmd.Err(), redis.Nil) {
				return nil, fmt.Errorf("cache get key %s: %w", keys[i], cmd.Err())
			}
			continue // skip missing keys
		}
		var val interface{}
		if err := cm.unmarshal([]byte(cmd.Val()), &val, config.Compression); err != nil {
			continue // or log and skip
		}
		result[keys[i]] = val
	}
	return result, nil
}

// --- SAFE PATTERN INVALIDATION (using SCAN) ---

func (cm *CacheManager) InvalidatePattern(ctx context.Context, pattern string, config CacheConfig) error {
	fullPattern := cm.buildKey(config.KeyPrefix, pattern)
	var cursor uint64
	const count = 100
	pipe := cm.client.TxPipeline()

	for {
		keys, next, err := cm.client.Scan(ctx, cursor, fullPattern, count).Result()
		if err != nil {
			return fmt.Errorf("cache scan: %w", err)
		}

		if len(keys) > 0 {
			pipe.Del(ctx, keys...)
		}

		cursor = next
		if cursor == 0 {
			break
		}
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("cache invalidate exec: %w", err)
	}
	return nil
}

// --- COUNTER OPERATIONS ---

func (cm *CacheManager) Increment(ctx context.Context, key string, config CacheConfig) (int64, error) {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	return cm.client.Incr(ctx, fullKey).Result()
}

func (cm *CacheManager) Decrement(ctx context.Context, key string, config CacheConfig) (int64, error) {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	return cm.client.Decr(ctx, fullKey).Result()
}

// --- EXPIRY OPERATIONS ---

func (cm *CacheManager) SetExpiry(ctx context.Context, key string, config CacheConfig, ttl time.Duration) error {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	return cm.client.Expire(ctx, fullKey, ttl).Err()
}

func (cm *CacheManager) GetTTL(ctx context.Context, key string, config CacheConfig) (time.Duration, error) {
	fullKey := cm.buildKey(config.KeyPrefix, key)
	return cm.client.TTL(ctx, fullKey).Result()
}

// --- UTILITY FUNCTIONS ---

func (cm *CacheManager) buildKey(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", prefix, key)
}

func (cm *CacheManager) marshal(v interface{}, comp CompressionType) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}

	switch comp {
	case GzipCompression:
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		if _, err := gz.Write(data); err != nil {
			return nil, err
		}
		if err := gz.Close(); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	default:
		return data, nil
	}
}

func (cm *CacheManager) unmarshal(data []byte, v interface{}, comp CompressionType) error {
	var raw []byte

	switch comp {
	case GzipCompression:
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return err
		}
		defer gz.Close()
		raw, err = io.ReadAll(gz)
		if err != nil {
			return err
		}
	default:
		raw = data
	}

	return json.Unmarshal(raw, v)
}

// --- HEALTH CHECK ---

func (cm *CacheManager) HealthCheck(ctx context.Context) error {
	return cm.client.Ping(ctx).Err()
}

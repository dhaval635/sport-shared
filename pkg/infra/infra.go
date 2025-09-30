package infra

import (
    "fmt"
    "time"

    "github.com/DhavalSuthar-24/sporttt/shared/pkg/cache"
    "github.com/DhavalSuthar-24/sporttt/shared/pkg/config"
    "github.com/DhavalSuthar-24/sporttt/shared/pkg/events"
    "github.com/redis/go-redis/v9"
    "github.com/sirupsen/logrus"
)

// RedisFromConfig returns a ready redis client.
func RedisFromConfig(cfg *config.Config) *redis.Client {
    return redis.NewClient(&redis.Options{
        Addr:         cfg.GetRedisAddr(),
        Password:     cfg.Redis.Password,
        DB:           cfg.Redis.DB,
        PoolSize:     cfg.Redis.PoolSize,
        MinIdleConns: cfg.Redis.MinIdleConns,
        ReadTimeout:  cfg.Redis.ReadTimeout,
        WriteTimeout: cfg.Redis.WriteTimeout,
        DialTimeout:  cfg.Redis.DialTimeout,
        PoolTimeout:  cfg.Redis.PoolTimeout,
    })
}

// CacheManager returns a cache manager using the provided redis client.
func CacheManager(redisClient *redis.Client) *cache.CacheManager {
    return cache.NewCacheManager(redisClient)
}

// EventsPublisher creates a Publisher using config and logger.
func EventsPublisher(cfg *config.Config, logger *logrus.Logger, source string) (*events.Publisher, error) {
    if !cfg.RabbitMQ.Enabled {
        return nil, fmt.Errorf("rabbitmq disabled in config")
    }
    pub, err := events.NewPublisher(events.PublisherConfig{
        RabbitMQURL:   cfg.RabbitMQ.URL,
        Logger:        logger,
        ReconnectDelay: cfg.RabbitMQ.ReconnectDelay,
        MaxRetries:     cfg.RabbitMQ.MaxRetries,
        PrefetchCount:  cfg.RabbitMQ.PrefetchCount,
    })
    if err != nil { return nil, err }
    if source != "" { events.SetDefaultSource(source) }
    _ = time.Second // avoid import removal if no direct time usage elsewhere
    return pub, nil
}



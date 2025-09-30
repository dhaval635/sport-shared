Shared Go Package (infra/utilities only)

Overview
- Lightweight, reusable infra utilities for all microservices. No domain models or business logic.
- Backward compatible; changes follow semantic versioning.

Modules
- pkg/config: env-driven config loader and validation
- pkg/cache: Redis cache manager with optional gzip
- pkg/errors: standard error type and Gin responder
- pkg/events: RabbitMQ publisher/consumer client
- pkg/middleware: auth, rate limit, security helpers
- pkg/monitoring: Prometheus metrics and basic tracer
- pkg/oauth: OAuth helpers returning generic Account DTO
- pkg/repository: generic GORM repository
- pkg/response: consistent API response helpers
- pkg/retry: retry and circuit breaker utilities
- pkg/token: JWT helpers
- pkg/utils: general helpers + QR code utilities

Versioning
- Use semantic versioning: vMAJOR.MINOR.PATCH
- Backward compatibility: avoid breaking exported APIs; if unavoidable, increment MAJOR.

Release process
- Automatic via GitHub Actions release-please on merge to default branch
- Or manual: git tag vX.Y.Z && git push origin vX.Y.Z

CI/CD (recommended)
- Lint: golangci-lint run
- Test: go test ./...
- Module tidy: go mod tidy
- Release: on tag push, publish release notes

Usage examples

Config
```go
cfg, _ := config.LoadConfig("user-ms")
addr := cfg.GetServerAddr()
```

Cache
```go
cm := cache.NewCacheManager(redisClient)
_ = cm.Set(ctx, "key", map[string]string{"a":"b"}, cache.CacheConfig{TTL: time.Minute})
```

Events
```go
pub, _ := events.NewPublisher(events.PublisherConfig{RabbitMQURL: cfg.RabbitMQ.URL})
_ = pub.PublishSystemEvent(ctx, events.EventTypeSystemAlert, map[string]interface{}{"msg":"ok"})
```

OAuth
```go
om := oauth.NewOAuthManager(clientID, clientSecret, redirectURL)
url, _ := om.GetAuthURL("google", state)
tok, _ := om.ExchangeCode("google", code)
info, _ := om.GetUserInfo("google", tok)
acct := om.BuildAccount(info, tok)
```

JWT
```go
tokenStr, _ := token.GenerateAccessToken(1, "user", "u@example.com", nil, nil, secret)
```

Prometheus
```go
mc := monitoring.NewMetricsCollector(logrus.New())
r.GET("/metrics", mc.GetHandler())
```

Guidelines
- Keep it infra-only; no service-specific models or business logic
- Prefer composable small utilities; stable APIs
- Document new exported functions and provide examples

CI/CD
- See `.github/workflows/ci.yml` and `release.yml`
- See `PUBLISHING.md` for automated publishing details


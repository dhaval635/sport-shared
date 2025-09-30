Master Guide: Using shared infrastructure package

Principles
- Only infra/utilities; no service-specific models or business rules.
- Backward compatible APIs; follow semver.

Initialize config
```go
cfg, err := config.LoadConfig("user-ms")
if err != nil { panic(err) }
```

Wire Redis and Cache
```go
redisClient := infra.RedisFromConfig(cfg)
cm := infra.CacheManager(redisClient)
_ = cm.Set(context.Background(), "key", map[string]string{"a":"b"}, cache.CacheConfig{TTL: time.Minute})
```

Events: Publisher and Consumer
```go
logger := logrus.New()
pub, _ := infra.EventsPublisher(cfg, logger, "user-ms")
evt := events.NewEvent(events.EventTypeUserCreated, "", map[string]interface{}{"user_id": 1})
_ = pub.PublishEvent(context.Background(), evt)

consumer, _ := events.NewConsumer(cfg.RabbitMQ.URL, logger)
_ = consumer.ConsumeUserEvents(context.Background(), events.EventHandlerFunc(func(ctx context.Context, e *events.Event) error {
  return nil
}))
```

HTTP responses
```go
response.Success(c, 200, "ok", map[string]any{"x":1})
response.Error(c, 400, "bad input")
```

Middleware: Auth, Security, Rate limit
```go
auth := middleware.NewAuthMiddleware(middleware.AuthConfig{
  JWTSecret: cfg.JWT.AccessTokenSecret,
  RedisClient: redisClient,
  UserProvider: myUserProvider,
})
// r.Use(auth.RequireAuth())

sec := middleware.NewSecurityMiddleware(middleware.SecurityConfig{MaxBodySize: 10<<20})
// r.Use(sec.SecureHeaders(), sec.ValidateRequest(), sec.CORSMiddleware())

rl := middleware.NewRateLimiter(redisClient)
// r.Use(rl.Limit(middleware.RateLimitConfig{Requests: 100, Window: time.Minute}))
```

Monitoring: Prometheus
```go
mc := monitoring.NewMetricsCollector(logger)
// r.GET("/metrics", mc.GetHandler())
// r.Use(mc.MetricsMiddleware(cfg.App.ServiceName))
```

OAuth
```go
om := oauth.NewOAuthManager(clientID, clientSecret, redirectURL)
_ , _ = om.GetAuthURL("google", state)
tok, _ := om.ExchangeCode("google", code)
info, _ := om.GetUserInfo("google", tok)
acct := om.BuildAccount(info, tok)
```

JWT
```go
access, _ := token.GenerateAccessToken(1, "user", "u@example.com", nil, nil, cfg.JWT.AccessTokenSecret)
```

Repository (GORM)
```go
type User struct { ID uint; Name string }
var db *gorm.DB
repo := repository.NewBaseRepository[User](db)
_ = repo.Create(ctx, &User{Name: "A"})
```

Retry/CircuitBreaker
```go
rty := retry.NewRetryer(logger)
_ = rty.Execute(func() error { return nil })
_, _ = rty.ExecuteWithResult(func() (interface{}, error) { return 123, nil })
cb := retry.NewCircuitBreaker(5, time.Minute)
_ = cb.Execute(func() error { return nil })
```

QR codes (no hardcoded URLs)
```go
_, base64PNG, _ := utils.GenerateUserQRCode("https://example.com", 1, "alice", "")
```

Notes
- Use `pkg/infra` to minimize wiring code in each service.
- Avoid importing any service domain models here; adapt via small interfaces (e.g., UserProvider).


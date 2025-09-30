package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

// Sensitive fields that should never be logged
var sensitiveFields = map[string]bool{
	"Password":           true,
	"AccessTokenSecret":  true,
	"RefreshTokenSecret": true,
	"APIKey":             true,
	"TLSCertFile":        true, // path may be sensitive
	"TLSKeyFile":         true,
}

// Config holds all application configuration
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Server   ServerConfig   `mapstructure:"server"`
	Security SecurityConfig `mapstructure:"security"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	Metrics  MetricsConfig  `mapstructure:"metrics"`
	Tracing  TracingConfig  `mapstructure:"tracing"`
}

// --- STRUCT DEFINITIONS (unchanged, but add `mapstructure` tags for future Viper support) ---
// [Keep your existing structs here — they are good!]
// Only add `mapstructure:"..."` tags if you plan to use Viper later.

// LoadConfig loads configuration with environment-specific overrides
func LoadConfig(serviceName string) (*Config, error) {
	// Load .env in dev only (optional)
	if os.Getenv("APP_ENV") != "production" {
		_ = godotenv.Load()
	}

	cfg := &Config{}

	// App
	cfg.App = AppConfig{
		Name:        getEnv("APP_NAME", "SportTT"),
		Version:     getEnv("APP_VERSION", "1.0.0"),
		Environment: getEnv("APP_ENV", "development"),
		Debug:       getEnvBool("APP_DEBUG", false),
		Timezone:    getEnv("APP_TIMEZONE", "UTC"),
		ServiceName: serviceName,
	}

	// Database
	cfg.Database = DatabaseConfig{
		Host:          getEnv("DB_HOST", "localhost"),
		Port:          getEnvInt("DB_PORT", 5432),
		User:          getEnv("DB_USER", "sporttt"),
		Password:      os.Getenv("DB_PASSWORD"), // no default in prod!
		DBName:        getEnv("DB_NAME", "sporttt"),
		SSLMode:       getEnv("DB_SSL_MODE", "disable"),
		MaxOpenConns:  getEnvInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:  getEnvInt("DB_MAX_IDLE_CONNS", 5),
		MaxLifetime:   getEnvDuration("DB_MAX_LIFETIME", 5*time.Minute),
		Timeout:       getEnvDuration("DB_TIMEOUT", 30*time.Second),
		AutoMigrate:   getEnvBool("DB_AUTO_MIGRATE", false),
		LogLevel:      getEnv("DB_LOG_LEVEL", "warn"),
		SlowThreshold: getEnvDuration("DB_SLOW_THRESHOLD", 200*time.Millisecond),
	}

	// Redis
	cfg.Redis = RedisConfig{
		Host:         getEnv("REDIS_HOST", "localhost"),
		Port:         getEnvInt("REDIS_PORT", 6379),
		Password:     os.Getenv("REDIS_PASSWORD"),
		DB:           getEnvInt("REDIS_DB", 0),
		PoolSize:     getEnvInt("REDIS_POOL_SIZE", 10),
		MinIdleConns: getEnvInt("REDIS_MIN_IDLE_CONNS", 5),
		MaxRetries:   getEnvInt("REDIS_MAX_RETRIES", 3),
		DialTimeout:  getEnvDuration("REDIS_DIAL_TIMEOUT", 5*time.Second),
		ReadTimeout:  getEnvDuration("REDIS_READ_TIMEOUT", 3*time.Second),
		WriteTimeout: getEnvDuration("REDIS_WRITE_TIMEOUT", 3*time.Second),
		PoolTimeout:  getEnvDuration("REDIS_POOL_TIMEOUT", 4*time.Second),
		IdleTimeout:  getEnvDuration("REDIS_IDLE_TIMEOUT", 5*time.Minute),
		Enabled:      getEnvBool("REDIS_ENABLED", true),
	}

	// RabbitMQ
	cfg.RabbitMQ = RabbitMQConfig{
		URL:            getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		ReconnectDelay: getEnvDuration("RABBITMQ_RECONNECT_DELAY", 5*time.Second),
		MaxRetries:     getEnvInt("RABBITMQ_MAX_RETRIES", 5),
		PrefetchCount:  getEnvInt("RABBITMQ_PREFETCH_COUNT", 1),
		HeartbeatSec:   getEnvInt("RABBITMQ_HEARTBEAT", 60),
		Enabled:        getEnvBool("RABBITMQ_ENABLED", true),
	}

	// JWT
	cfg.JWT = JWTConfig{
		AccessTokenSecret:  os.Getenv("JWT_ACCESS_SECRET"),
		RefreshTokenSecret: os.Getenv("JWT_REFRESH_SECRET"),
		AccessTokenExpiry:  getEnvDuration("JWT_ACCESS_EXPIRY", 1*time.Hour),
		RefreshTokenExpiry: getEnvDuration("JWT_REFRESH_EXPIRY", 7*24*time.Hour),
		Issuer:             getEnv("JWT_ISSUER", "SportTT"),
		Audience:           getEnv("JWT_AUDIENCE", "SportTT-Users"),
		Algorithm:          getEnv("JWT_ALGORITHM", "HS256"),
	}

	// Server
	cfg.Server = ServerConfig{
		Host:            getEnv("SERVER_HOST", "0.0.0.0"),
		Port:            getEnvInt("SERVER_PORT", 8080),
		ReadTimeout:     getEnvDuration("SERVER_READ_TIMEOUT", 30*time.Second),
		WriteTimeout:    getEnvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout:     getEnvDuration("SERVER_IDLE_TIMEOUT", 120*time.Second),
		ShutdownTimeout: getEnvDuration("SERVER_SHUTDOWN_TIMEOUT", 30*time.Second),
		TLSEnabled:      getEnvBool("SERVER_TLS_ENABLED", false),
		TLSCertFile:     getEnv("SERVER_TLS_CERT", ""),
		TLSKeyFile:      getEnv("SERVER_TLS_KEY", ""),
	}

	// Security
	cfg.Security = SecurityConfig{
		RateLimitRequests: getEnvInt("RATE_LIMIT_REQUESTS", 100),
		RateLimitWindow:   getEnvDuration("RATE_LIMIT_WINDOW", 1*time.Minute),
		MaxRequestSize:    getEnvInt64("MAX_REQUEST_SIZE", 10<<20),
		AllowedOrigins:    getEnvSlice("ALLOWED_ORIGINS", []string{"*"}),
		CORSEnabled:       getEnvBool("CORS_ENABLED", true),
		TrustedProxies:    getEnvSlice("TRUSTED_PROXIES", []string{}),
		APIKeyEnabled:     getEnvBool("API_KEY_ENABLED", false),
		APIKeyHeader:      getEnv("API_KEY_HEADER", "X-API-Key"),
	}

	// Logging
	cfg.Logging = LoggingConfig{
		Level:      getEnv("LOG_LEVEL", "info"),
		Format:     getEnv("LOG_FORMAT", "json"),
		Output:     getEnv("LOG_OUTPUT", "stdout"),
		FileOutput: getEnv("LOG_FILE_OUTPUT", ""),
		MaxSize:    getEnvInt("LOG_MAX_SIZE", 100),
		MaxBackups: getEnvInt("LOG_MAX_BACKUPS", 3),
		MaxAge:     getEnvInt("LOG_MAX_AGE", 28),
		Compress:   getEnvBool("LOG_COMPRESS", true),
	}

	// Metrics
	cfg.Metrics = MetricsConfig{
		Enabled:   getEnvBool("METRICS_ENABLED", true),
		Port:      getEnvInt("METRICS_PORT", 9090),
		Path:      getEnv("METRICS_PATH", "/metrics"),
		Namespace: getEnv("METRICS_NAMESPACE", "sporttt"),
	}

	// Tracing
	cfg.Tracing = TracingConfig{
		Enabled:      getEnvBool("TRACING_ENABLED", false),
		ServiceName:  serviceName,
		CollectorURL: getEnv("TRACING_COLLECTOR_URL", "http://localhost:14268/api/traces"),
		SampleRate:   getEnvFloat("TRACING_SAMPLE_RATE", 0.1),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

// Validate ensures critical config is present
func (c *Config) Validate() error {
	env := c.App.Environment

	// JWT secrets are ALWAYS required
	if c.JWT.AccessTokenSecret == "" {
		return fmt.Errorf("JWT_ACCESS_SECRET is required")
	}
	if c.JWT.RefreshTokenSecret == "" {
		return fmt.Errorf("JWT_REFRESH_SECRET is required")
	}

	// DB password required in production
	if env == "production" && c.Database.Password == "" {
		return fmt.Errorf("DB_PASSWORD is required in production")
	}

	// Redis password recommended in production
	if env == "production" && c.Redis.Enabled && c.Redis.Password == "" {
		logrus.Warn("REDIS_PASSWORD is empty in production")
	}

	// Server port
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// TLS files
	if c.Server.TLSEnabled {
		if c.Server.TLSCertFile == "" {
			return fmt.Errorf("SERVER_TLS_CERT required when TLS enabled")
		}
		if c.Server.TLSKeyFile == "" {
			return fmt.Errorf("SERVER_TLS_KEY required when TLS enabled")
		}
	}

	// RabbitMQ URL
	if c.RabbitMQ.Enabled && c.RabbitMQ.URL == "" {
		return fmt.Errorf("RABBITMQ_URL is required when enabled")
	}

	// Tracing
	if c.Tracing.Enabled && c.Tracing.CollectorURL == "" {
		return fmt.Errorf("TRACING_COLLECTOR_URL is required when tracing enabled")
	}

	return nil
}

// --- Helper Methods (unchanged but improved comments) ---

func (c *Config) GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host, c.Database.Port, c.Database.User,
		c.Database.Password, c.Database.DBName, c.Database.SSLMode)
}

func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.Redis.Host, c.Redis.Port)
}

func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

func (c *Config) IsProduction() bool {
	return c.App.Environment == "production"
}

func (c *Config) IsDevelopment() bool {
	return c.App.Environment == "development"
}

func (c *Config) GetLogLevel() logrus.Level {
	level, err := logrus.ParseLevel(c.Logging.Level)
	if err != nil {
		return logrus.InfoLevel
	}
	return level
}

// Redact returns a copy of config with sensitive fields masked
func (c *Config) Redact() *Config {
	redacted := *c
	redacted.Database.Password = "***REDACTED***"
	redacted.Redis.Password = "***REDACTED***"
	redacted.JWT.AccessTokenSecret = "***REDACTED***"
	redacted.JWT.RefreshTokenSecret = "***REDACTED***"
	return &redacted
}

// --- ENV HELPERS (keep as-is, but note: they are testable via os.Setenv) ---

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		return parts
	}
	return defaultValue
}

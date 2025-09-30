package config

import "time"

type AppConfig struct {
    Name        string `mapstructure:"name"`
    Version     string `mapstructure:"version"`
    Environment string `mapstructure:"environment"`
    Debug       bool   `mapstructure:"debug"`
    Timezone    string `mapstructure:"timezone"`
    ServiceName string `mapstructure:"service_name"`
}

type DatabaseConfig struct {
    Host          string        `mapstructure:"host"`
    Port          int           `mapstructure:"port"`
    User          string        `mapstructure:"user"`
    Password      string        `mapstructure:"password"`
    DBName        string        `mapstructure:"dbname"`
    SSLMode       string        `mapstructure:"sslmode"`
    MaxOpenConns  int           `mapstructure:"max_open_conns"`
    MaxIdleConns  int           `mapstructure:"max_idle_conns"`
    MaxLifetime   time.Duration `mapstructure:"max_lifetime"`
    Timeout       time.Duration `mapstructure:"timeout"`
    AutoMigrate   bool          `mapstructure:"auto_migrate"`
    LogLevel      string        `mapstructure:"log_level"`
    SlowThreshold time.Duration `mapstructure:"slow_threshold"`
}

type RedisConfig struct {
    Host         string        `mapstructure:"host"`
    Port         int           `mapstructure:"port"`
    Password     string        `mapstructure:"password"`
    DB           int           `mapstructure:"db"`
    PoolSize     int           `mapstructure:"pool_size"`
    MinIdleConns int           `mapstructure:"min_idle_conns"`
    MaxRetries   int           `mapstructure:"max_retries"`
    DialTimeout  time.Duration `mapstructure:"dial_timeout"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout"`
    WriteTimeout time.Duration `mapstructure:"write_timeout"`
    PoolTimeout  time.Duration `mapstructure:"pool_timeout"`
    IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
    Enabled      bool          `mapstructure:"enabled"`
}

type RabbitMQConfig struct {
    URL            string        `mapstructure:"url"`
    ReconnectDelay time.Duration `mapstructure:"reconnect_delay"`
    MaxRetries     int           `mapstructure:"max_retries"`
    PrefetchCount  int           `mapstructure:"prefetch_count"`
    HeartbeatSec   int           `mapstructure:"heartbeat_sec"`
    Enabled        bool          `mapstructure:"enabled"`
}

type JWTConfig struct {
    AccessTokenSecret  string        `mapstructure:"access_token_secret"`
    RefreshTokenSecret string        `mapstructure:"refresh_token_secret"`
    AccessTokenExpiry  time.Duration `mapstructure:"access_token_expiry"`
    RefreshTokenExpiry time.Duration `mapstructure:"refresh_token_expiry"`
    Issuer             string        `mapstructure:"issuer"`
    Audience           string        `mapstructure:"audience"`
    Algorithm          string        `mapstructure:"algorithm"`
}

type ServerConfig struct {
    Host            string        `mapstructure:"host"`
    Port            int           `mapstructure:"port"`
    ReadTimeout     time.Duration `mapstructure:"read_timeout"`
    WriteTimeout    time.Duration `mapstructure:"write_timeout"`
    IdleTimeout     time.Duration `mapstructure:"idle_timeout"`
    ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
    TLSEnabled      bool          `mapstructure:"tls_enabled"`
    TLSCertFile     string        `mapstructure:"tls_cert_file"`
    TLSKeyFile      string        `mapstructure:"tls_key_file"`
}

type SecurityConfig struct {
    RateLimitRequests int           `mapstructure:"rate_limit_requests"`
    RateLimitWindow   time.Duration `mapstructure:"rate_limit_window"`
    MaxRequestSize    int64         `mapstructure:"max_request_size"`
    AllowedOrigins    []string      `mapstructure:"allowed_origins"`
    CORSEnabled       bool          `mapstructure:"cors_enabled"`
    TrustedProxies    []string      `mapstructure:"trusted_proxies"`
    APIKeyEnabled     bool          `mapstructure:"api_key_enabled"`
    APIKeyHeader      string        `mapstructure:"api_key_header"`
}

type LoggingConfig struct {
    Level      string `mapstructure:"level"`
    Format     string `mapstructure:"format"`
    Output     string `mapstructure:"output"`
    FileOutput string `mapstructure:"file_output"`
    MaxSize    int    `mapstructure:"max_size"`
    MaxBackups int    `mapstructure:"max_backups"`
    MaxAge     int    `mapstructure:"max_age"`
    Compress   bool   `mapstructure:"compress"`
}

type MetricsConfig struct {
    Enabled   bool   `mapstructure:"enabled"`
    Port      int    `mapstructure:"port"`
    Path      string `mapstructure:"path"`
    Namespace string `mapstructure:"namespace"`
}

type TracingConfig struct {
    Enabled      bool    `mapstructure:"enabled"`
    ServiceName  string  `mapstructure:"service_name"`
    CollectorURL string  `mapstructure:"collector_url"`
    SampleRate   float64 `mapstructure:"sample_rate"`
}



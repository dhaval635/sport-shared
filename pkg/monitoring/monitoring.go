package monitoring

import (
    "fmt"
    "strconv"
    "time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/sirupsen/logrus"
)

// MetricsCollector collects and exposes metrics
type MetricsCollector struct {
	// HTTP metrics
	httpRequestsTotal     *prometheus.CounterVec
	httpRequestDuration   *prometheus.HistogramVec
	httpRequestSize       *prometheus.HistogramVec
	httpResponseSize      *prometheus.HistogramVec
	httpActiveConnections *prometheus.GaugeVec
	
	// Business metrics
	businessOperationsTotal *prometheus.CounterVec
	businessOperationDuration *prometheus.HistogramVec
	businessOperationErrors   *prometheus.CounterVec
	
	// System metrics
	systemMemoryUsage    *prometheus.GaugeVec
	systemCPUUsage       *prometheus.GaugeVec
	systemDiskUsage      *prometheus.GaugeVec
	systemNetworkIO      *prometheus.CounterVec
	
	// Database metrics
	databaseConnections    *prometheus.GaugeVec
	databaseQueryDuration  *prometheus.HistogramVec
	databaseQueryErrors    *prometheus.CounterVec
	databaseTransactions   *prometheus.CounterVec
	
	// Cache metrics
	cacheHits      *prometheus.CounterVec
	cacheMisses    *prometheus.CounterVec
	cacheOperations *prometheus.CounterVec
	cacheSize      *prometheus.GaugeVec
	
	// Event metrics
	eventsPublished   *prometheus.CounterVec
	eventsConsumed    *prometheus.CounterVec
	eventsProcessed   *prometheus.CounterVec
	eventsFailed      *prometheus.CounterVec
	eventQueueSize    *prometheus.GaugeVec
	
	// Custom metrics
	customCounters   map[string]*prometheus.CounterVec
	customGauges     map[string]*prometheus.GaugeVec
	customHistograms map[string]*prometheus.HistogramVec
	
	registry *prometheus.Registry
	logger   *logrus.Logger
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(logger *logrus.Logger) *MetricsCollector {
	registry := prometheus.NewRegistry()
	
	mc := &MetricsCollector{
		registry: registry,
		logger:   logger,
		customCounters:   make(map[string]*prometheus.CounterVec),
		customGauges:     make(map[string]*prometheus.GaugeVec),
		customHistograms: make(map[string]*prometheus.HistogramVec),
	}
	
	mc.initializeMetrics()
	return mc
}

// initializeMetrics initializes all metrics
func (mc *MetricsCollector) initializeMetrics() {
	// HTTP metrics
	mc.httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status_code", "service"},
	)
	
	mc.httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint", "status_code", "service"},
	)
	
	mc.httpRequestSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_size_bytes",
			Help:    "HTTP request size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "endpoint", "service"},
	)
	
	mc.httpResponseSize = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "HTTP response size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 8),
		},
		[]string{"method", "endpoint", "status_code", "service"},
	)
	
	mc.httpActiveConnections = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "http_active_connections",
			Help: "Number of active HTTP connections",
		},
		[]string{"service"},
	)
	
	// Business metrics
	mc.businessOperationsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "business_operations_total",
			Help: "Total number of business operations",
		},
		[]string{"operation", "service", "status"},
	)
	
	mc.businessOperationDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "business_operation_duration_seconds",
			Help:    "Business operation duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation", "service"},
	)
	
	mc.businessOperationErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "business_operation_errors_total",
			Help: "Total number of business operation errors",
		},
		[]string{"operation", "service", "error_type"},
	)
	
	// System metrics
	mc.systemMemoryUsage = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "system_memory_usage_bytes",
			Help: "System memory usage in bytes",
		},
		[]string{"type", "service"},
	)
	
	mc.systemCPUUsage = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "system_cpu_usage_percent",
			Help: "System CPU usage percentage",
		},
		[]string{"service"},
	)
	
	mc.systemDiskUsage = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "system_disk_usage_bytes",
			Help: "System disk usage in bytes",
		},
		[]string{"device", "service"},
	)
	
	mc.systemNetworkIO = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "system_network_io_bytes",
			Help: "System network I/O in bytes",
		},
		[]string{"direction", "interface", "service"},
	)
	
	// Database metrics
	mc.databaseConnections = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "database_connections",
			Help: "Number of database connections",
		},
		[]string{"state", "service"},
	)
	
	mc.databaseQueryDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "database_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"query", "service"},
	)
	
	mc.databaseQueryErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_query_errors_total",
			Help: "Total number of database query errors",
		},
		[]string{"query", "service", "error_type"},
	)
	
	mc.databaseTransactions = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "database_transactions_total",
			Help: "Total number of database transactions",
		},
		[]string{"type", "service", "status"},
	)
	
	// Cache metrics
	mc.cacheHits = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"cache", "service"},
	)
	
	mc.cacheMisses = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"cache", "service"},
	)
	
	mc.cacheOperations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_operations_total",
			Help: "Total number of cache operations",
		},
		[]string{"operation", "cache", "service", "status"},
	)
	
	mc.cacheSize = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cache_size_bytes",
			Help: "Cache size in bytes",
		},
		[]string{"cache", "service"},
	)
	
	// Event metrics
	mc.eventsPublished = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "events_published_total",
			Help: "Total number of events published",
		},
		[]string{"event_type", "service"},
	)
	
	mc.eventsConsumed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "events_consumed_total",
			Help: "Total number of events consumed",
		},
		[]string{"event_type", "service"},
	)
	
	mc.eventsProcessed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "events_processed_total",
			Help: "Total number of events processed",
		},
		[]string{"event_type", "service", "status"},
	)
	
	mc.eventsFailed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "events_failed_total",
			Help: "Total number of events failed",
		},
		[]string{"event_type", "service", "error_type"},
	)
	
	mc.eventQueueSize = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "event_queue_size",
			Help: "Event queue size",
		},
		[]string{"queue", "service"},
	)
	
	// Register all metrics
	mc.registerMetrics()
}

// registerMetrics registers all metrics with the registry
func (mc *MetricsCollector) registerMetrics() {
	// HTTP metrics
	mc.registry.MustRegister(mc.httpRequestsTotal)
	mc.registry.MustRegister(mc.httpRequestDuration)
	mc.registry.MustRegister(mc.httpRequestSize)
	mc.registry.MustRegister(mc.httpResponseSize)
	mc.registry.MustRegister(mc.httpActiveConnections)
	
	// Business metrics
	mc.registry.MustRegister(mc.businessOperationsTotal)
	mc.registry.MustRegister(mc.businessOperationDuration)
	mc.registry.MustRegister(mc.businessOperationErrors)
	
	// System metrics
	mc.registry.MustRegister(mc.systemMemoryUsage)
	mc.registry.MustRegister(mc.systemCPUUsage)
	mc.registry.MustRegister(mc.systemDiskUsage)
	mc.registry.MustRegister(mc.systemNetworkIO)
	
	// Database metrics
	mc.registry.MustRegister(mc.databaseConnections)
	mc.registry.MustRegister(mc.databaseQueryDuration)
	mc.registry.MustRegister(mc.databaseQueryErrors)
	mc.registry.MustRegister(mc.databaseTransactions)
	
	// Cache metrics
	mc.registry.MustRegister(mc.cacheHits)
	mc.registry.MustRegister(mc.cacheMisses)
	mc.registry.MustRegister(mc.cacheOperations)
	mc.registry.MustRegister(mc.cacheSize)
	
	// Event metrics
	mc.registry.MustRegister(mc.eventsPublished)
	mc.registry.MustRegister(mc.eventsConsumed)
	mc.registry.MustRegister(mc.eventsProcessed)
	mc.registry.MustRegister(mc.eventsFailed)
	mc.registry.MustRegister(mc.eventQueueSize)
}

// GetRegistry returns the Prometheus registry
func (mc *MetricsCollector) GetRegistry() *prometheus.Registry {
	return mc.registry
}

// GetHandler returns a Gin handler for metrics endpoint
func (mc *MetricsCollector) GetHandler() gin.HandlerFunc {
	handler := promhttp.HandlerFor(mc.registry, promhttp.HandlerOpts{})
	return func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}
}

// HTTP Metrics

// RecordHTTPRequest records an HTTP request
func (mc *MetricsCollector) RecordHTTPRequest(method, endpoint, statusCode, service string, duration time.Duration, requestSize, responseSize int64) {
	mc.httpRequestsTotal.WithLabelValues(method, endpoint, statusCode, service).Inc()
	mc.httpRequestDuration.WithLabelValues(method, endpoint, statusCode, service).Observe(duration.Seconds())
	mc.httpRequestSize.WithLabelValues(method, endpoint, service).Observe(float64(requestSize))
	mc.httpResponseSize.WithLabelValues(method, endpoint, statusCode, service).Observe(float64(responseSize))
}

// SetHTTPActiveConnections sets the number of active HTTP connections
func (mc *MetricsCollector) SetHTTPActiveConnections(service string, count float64) {
	mc.httpActiveConnections.WithLabelValues(service).Set(count)
}

// Business Metrics

// RecordBusinessOperation records a business operation
func (mc *MetricsCollector) RecordBusinessOperation(operation, service, status string, duration time.Duration) {
	mc.businessOperationsTotal.WithLabelValues(operation, service, status).Inc()
	mc.businessOperationDuration.WithLabelValues(operation, service).Observe(duration.Seconds())
}

// RecordBusinessOperationError records a business operation error
func (mc *MetricsCollector) RecordBusinessOperationError(operation, service, errorType string) {
	mc.businessOperationErrors.WithLabelValues(operation, service, errorType).Inc()
}

// System Metrics

// SetSystemMemoryUsage sets system memory usage
func (mc *MetricsCollector) SetSystemMemoryUsage(memoryType, service string, usage float64) {
	mc.systemMemoryUsage.WithLabelValues(memoryType, service).Set(usage)
}

// SetSystemCPUUsage sets system CPU usage
func (mc *MetricsCollector) SetSystemCPUUsage(service string, usage float64) {
	mc.systemCPUUsage.WithLabelValues(service).Set(usage)
}

// SetSystemDiskUsage sets system disk usage
func (mc *MetricsCollector) SetSystemDiskUsage(device, service string, usage float64) {
	mc.systemDiskUsage.WithLabelValues(device, service).Set(usage)
}

// RecordSystemNetworkIO records system network I/O
func (mc *MetricsCollector) RecordSystemNetworkIO(direction, interfaceName, service string, bytes float64) {
	mc.systemNetworkIO.WithLabelValues(direction, interfaceName, service).Add(bytes)
}

// Database Metrics

// SetDatabaseConnections sets database connections
func (mc *MetricsCollector) SetDatabaseConnections(state, service string, count float64) {
	mc.databaseConnections.WithLabelValues(state, service).Set(count)
}

// RecordDatabaseQuery records a database query
func (mc *MetricsCollector) RecordDatabaseQuery(query, service string, duration time.Duration) {
	mc.databaseQueryDuration.WithLabelValues(query, service).Observe(duration.Seconds())
}

// RecordDatabaseQueryError records a database query error
func (mc *MetricsCollector) RecordDatabaseQueryError(query, service, errorType string) {
	mc.databaseQueryErrors.WithLabelValues(query, service, errorType).Inc()
}

// RecordDatabaseTransaction records a database transaction
func (mc *MetricsCollector) RecordDatabaseTransaction(transactionType, service, status string) {
	mc.databaseTransactions.WithLabelValues(transactionType, service, status).Inc()
}

// Cache Metrics

// RecordCacheHit records a cache hit
func (mc *MetricsCollector) RecordCacheHit(cache, service string) {
	mc.cacheHits.WithLabelValues(cache, service).Inc()
}

// RecordCacheMiss records a cache miss
func (mc *MetricsCollector) RecordCacheMiss(cache, service string) {
	mc.cacheMisses.WithLabelValues(cache, service).Inc()
}

// RecordCacheOperation records a cache operation
func (mc *MetricsCollector) RecordCacheOperation(operation, cache, service, status string) {
	mc.cacheOperations.WithLabelValues(operation, cache, service, status).Inc()
}

// SetCacheSize sets cache size
func (mc *MetricsCollector) SetCacheSize(cache, service string, size float64) {
	mc.cacheSize.WithLabelValues(cache, service).Set(size)
}

// Event Metrics

// RecordEventPublished records an event published
func (mc *MetricsCollector) RecordEventPublished(eventType, service string) {
	mc.eventsPublished.WithLabelValues(eventType, service).Inc()
}

// RecordEventConsumed records an event consumed
func (mc *MetricsCollector) RecordEventConsumed(eventType, service string) {
	mc.eventsConsumed.WithLabelValues(eventType, service).Inc()
}

// RecordEventProcessed records an event processed
func (mc *MetricsCollector) RecordEventProcessed(eventType, service, status string) {
	mc.eventsProcessed.WithLabelValues(eventType, service, status).Inc()
}

// RecordEventFailed records an event failed
func (mc *MetricsCollector) RecordEventFailed(eventType, service, errorType string) {
	mc.eventsFailed.WithLabelValues(eventType, service, errorType).Inc()
}

// SetEventQueueSize sets event queue size
func (mc *MetricsCollector) SetEventQueueSize(queue, service string, size float64) {
	mc.eventQueueSize.WithLabelValues(queue, service).Set(size)
}

// Custom Metrics

// CreateCustomCounter creates a custom counter metric
func (mc *MetricsCollector) CreateCustomCounter(name, help string, labels []string) error {
	if _, exists := mc.customCounters[name]; exists {
		return fmt.Errorf("custom counter '%s' already exists", name)
	}
	
	counter := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: name,
			Help: help,
		},
		labels,
	)
	
	mc.customCounters[name] = counter
	mc.registry.MustRegister(counter)
	return nil
}

// CreateCustomGauge creates a custom gauge metric
func (mc *MetricsCollector) CreateCustomGauge(name, help string, labels []string) error {
	if _, exists := mc.customGauges[name]; exists {
		return fmt.Errorf("custom gauge '%s' already exists", name)
	}
	
	gauge := prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: name,
			Help: help,
		},
		labels,
	)
	
	mc.customGauges[name] = gauge
	mc.registry.MustRegister(gauge)
	return nil
}

// CreateCustomHistogram creates a custom histogram metric
func (mc *MetricsCollector) CreateCustomHistogram(name, help string, labels []string, buckets []float64) error {
	if _, exists := mc.customHistograms[name]; exists {
		return fmt.Errorf("custom histogram '%s' already exists", name)
	}
	
	histogram := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    name,
			Help:    help,
			Buckets: buckets,
		},
		labels,
	)
	
	mc.customHistograms[name] = histogram
	mc.registry.MustRegister(histogram)
	return nil
}

// RecordCustomCounter records a custom counter metric
func (mc *MetricsCollector) RecordCustomCounter(name string, labels map[string]string, value float64) error {
    counter, exists := mc.customCounters[name]
    if !exists {
        return fmt.Errorf("custom counter '%s' not found", name)
    }
    counter.With(labels).Add(value)
    return nil
}

// SetCustomGauge sets a custom gauge metric
func (mc *MetricsCollector) SetCustomGauge(name string, labels map[string]string, value float64) error {
    gauge, exists := mc.customGauges[name]
    if !exists {
        return fmt.Errorf("custom gauge '%s' not found", name)
    }
    gauge.With(labels).Set(value)
    return nil
}

// RecordCustomHistogram records a custom histogram metric
func (mc *MetricsCollector) RecordCustomHistogram(name string, labels map[string]string, value float64) error {
    histogram, exists := mc.customHistograms[name]
    if !exists {
        return fmt.Errorf("custom histogram '%s' not found", name)
    }
    histogram.With(labels).Observe(value)
    return nil
}

// Middleware

// MetricsMiddleware returns a Gin middleware for collecting HTTP metrics
func (mc *MetricsCollector) MetricsMiddleware(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		// Get request size
		requestSize := c.Request.ContentLength
		if requestSize < 0 {
			requestSize = 0
		}
		
		// Process request
		c.Next()
		
		// Calculate duration
		duration := time.Since(start)
		
		// Get response size
		responseSize := c.Writer.Size()
		if responseSize < 0 {
			responseSize = 0
		}
		
		// Record metrics
		statusCode := strconv.Itoa(c.Writer.Status())
		mc.RecordHTTPRequest(
			c.Request.Method,
			c.FullPath(),
			statusCode,
			serviceName,
			duration,
			requestSize,
			int64(responseSize),
		)
	}
}

// Tracing

// TraceContext represents a trace context
type TraceContext struct {
	TraceID   string
	SpanID    string
	ParentID  string
	Operation string
	StartTime time.Time
	Tags      map[string]string
}

// Tracer provides tracing functionality
type Tracer struct {
	serviceName string
	logger      *logrus.Logger
}

// NewTracer creates a new tracer
func NewTracer(serviceName string, logger *logrus.Logger) *Tracer {
	return &Tracer{
		serviceName: serviceName,
		logger:      logger,
	}
}

// StartSpan starts a new span
func (t *Tracer) StartSpan(operation string) *TraceContext {
	return &TraceContext{
		TraceID:   generateTraceID(),
		SpanID:    generateSpanID(),
		Operation: operation,
		StartTime: time.Now(),
		Tags:      make(map[string]string),
	}
}

// StartChildSpan starts a child span
func (t *Tracer) StartChildSpan(parent *TraceContext, operation string) *TraceContext {
	return &TraceContext{
		TraceID:   parent.TraceID,
		SpanID:    generateSpanID(),
		ParentID:  parent.SpanID,
		Operation: operation,
		StartTime: time.Now(),
		Tags:      make(map[string]string),
	}
}

// FinishSpan finishes a span
func (t *Tracer) FinishSpan(span *TraceContext) {
	duration := time.Since(span.StartTime)
	
	t.logger.WithFields(logrus.Fields{
		"trace_id":  span.TraceID,
		"span_id":   span.SpanID,
		"parent_id": span.ParentID,
		"operation": span.Operation,
		"duration":  duration,
		"tags":      span.Tags,
	}).Info("Span finished")
}

// AddTag adds a tag to a span
func (t *Tracer) AddTag(span *TraceContext, key, value string) {
	span.Tags[key] = value
}

// AddError adds an error tag to a span
func (t *Tracer) AddError(span *TraceContext, err error) {
	span.Tags["error"] = "true"
	span.Tags["error.message"] = err.Error()
}

// Helper functions

func generateTraceID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func generateSpanID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

package events

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// Publisher handles event publishing to RabbitMQ
type Publisher struct {
	rabbitMQ      *RabbitMQClient
	logger        *logrus.Logger
	mu            sync.RWMutex
	closed        bool
	publishCount  uint64
	failureCount  uint64
	metricsLogger MetricsLogger
    defaultSource string
}

// MetricsLogger interface for publishing metrics
type MetricsLogger interface {
	IncrementPublishCount(eventType string)
	IncrementFailureCount(eventType string, err error)
	RecordPublishDuration(eventType string, duration time.Duration)
}

// PublisherConfig holds publisher configuration
type PublisherConfig struct {
	RabbitMQURL    string
	Logger         *logrus.Logger
	MetricsLogger  MetricsLogger
	ReconnectDelay time.Duration
	MaxRetries     int
	PrefetchCount  int
    DefaultSource  string
}

// NewPublisher creates a new event publisher
func NewPublisher(config PublisherConfig) (*Publisher, error) {
	if config.Logger == nil {
		config.Logger = logrus.New()
	}

	rabbitConfig := RabbitMQConfig{
		URL:            config.RabbitMQURL,
		ReconnectDelay: config.ReconnectDelay,
		MaxRetries:     config.MaxRetries,
		Logger:         config.Logger,
		PrefetchCount:  config.PrefetchCount,
	}

	rabbitMQ, err := NewRabbitMQClient(rabbitConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create RabbitMQ client: %w", err)
	}

	// Declare all exchanges upfront
	exchanges := []string{
		"user.events",
		"sport.events",
		"venue.events",
		"booking.events",
		"payment.events",
		"notification.events",
		"team.events",
		"system.events",
	}

	for _, exchange := range exchanges {
		if err := rabbitMQ.DeclareExchange(ExchangeConfig{
			Name:    exchange,
			Type:    "topic",
			Durable: true,
		}); err != nil {
			rabbitMQ.Close()
			return nil, fmt.Errorf("failed to declare exchange %s: %w", exchange, err)
		}
	}

	return &Publisher{
		rabbitMQ:      rabbitMQ,
		logger:        config.Logger,
        metricsLogger: config.MetricsLogger,
        defaultSource: config.DefaultSource,
	}, nil
}

// PublishEvent publishes an event to RabbitMQ
func (p *Publisher) PublishEvent(ctx context.Context, event *Event) error {
	p.mu.RLock()
	if p.closed {
		p.mu.RUnlock()
		return fmt.Errorf("publisher is closed")
	}
	p.mu.RUnlock()

	if event == nil {
		return fmt.Errorf("event cannot be nil")
	}

    // Validate event
	if err := p.validateEvent(event); err != nil {
		return fmt.Errorf("event validation failed: %w", err)
	}

	// Set defaults
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
    if event.ID == "" {
		event.ID = GenerateEventID()
	}
	if event.Version == 0 {
		event.Version = 1
	}
    if event.Source == "" && p.defaultSource != "" {
        event.Source = p.defaultSource
    }

	// Track publish duration
	startTime := time.Now()

	// Publish event
	err := p.rabbitMQ.PublishEvent(ctx, event)

	duration := time.Since(startTime)

	// Log metrics
	if p.metricsLogger != nil {
		if err != nil {
			p.metricsLogger.IncrementFailureCount(event.Type, err)
		} else {
			p.metricsLogger.IncrementPublishCount(event.Type)
		}
		p.metricsLogger.RecordPublishDuration(event.Type, duration)
	}

	if err != nil {
		p.logger.WithFields(logrus.Fields{
			"event_id":   event.ID,
			"event_type": event.Type,
			"source":     event.Source,
			"error":      err,
			"duration":   duration,
		}).Error("Failed to publish event")
		return fmt.Errorf("failed to publish event: %w", err)
	}

	p.logger.WithFields(logrus.Fields{
		"event_id":   event.ID,
		"event_type": event.Type,
		"source":     event.Source,
		"duration":   duration,
	}).Debug("Event published successfully")

	return nil
}

// PublishBatch publishes multiple events in a batch
func (p *Publisher) PublishBatch(ctx context.Context, events []*Event) error {
	if len(events) == 0 {
		return nil
	}

	var errs []error
	for i, event := range events {
		if err := p.PublishEvent(ctx, event); err != nil {
			errs = append(errs, fmt.Errorf("failed to publish event %d: %w", i, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("batch publish completed with %d errors: %v", len(errs), errs)
	}

	return nil
}

// PublishUserEvent publishes a user-related event
func (p *Publisher) PublishUserEvent(ctx context.Context, eventType string, userID uint, data map[string]interface{}) error {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["user_id"] = userID

	event := NewEvent(eventType, SourceUserMS, data)
	return p.PublishEvent(ctx, event)
}

// PublishBookingEvent publishes a booking-related event
func (p *Publisher) PublishBookingEvent(ctx context.Context, eventType string, bookingID uint, data map[string]interface{}) error {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["booking_id"] = bookingID

	event := NewEvent(eventType, SourceBookingMS, data)
	return p.PublishEvent(ctx, event)
}

// PublishVenueEvent publishes a venue-related event
func (p *Publisher) PublishVenueEvent(ctx context.Context, eventType string, venueID uint, data map[string]interface{}) error {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["venue_id"] = venueID

	event := NewEvent(eventType, SourceSportMS, data)
	return p.PublishEvent(ctx, event)
}

// PublishTeamEvent publishes a team-related event
func (p *Publisher) PublishTeamEvent(ctx context.Context, eventType string, teamID uint, data map[string]interface{}) error {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["team_id"] = teamID

	event := NewEvent(eventType, SourceSportMS, data)
	return p.PublishEvent(ctx, event)
}

// PublishPaymentEvent publishes a payment-related event
func (p *Publisher) PublishPaymentEvent(ctx context.Context, eventType string, paymentID string, data map[string]interface{}) error {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["payment_id"] = paymentID

	event := NewEvent(eventType, SourceBookingMS, data)
	return p.PublishEvent(ctx, event)
}

// PublishNotificationEvent publishes a notification-related event
func (p *Publisher) PublishNotificationEvent(ctx context.Context, eventType string, notificationID uint, data map[string]interface{}) error {
	if data == nil {
		data = make(map[string]interface{})
	}
	data["notification_id"] = notificationID

	event := NewEvent(eventType, SourceNotificationMS, data)
	return p.PublishEvent(ctx, event)
}

// PublishSystemEvent publishes a system-related event
func (p *Publisher) PublishSystemEvent(ctx context.Context, eventType string, data map[string]interface{}) error {
	event := NewEvent(eventType, SourceAdminMS, data)
	return p.PublishEvent(ctx, event)
}

// Close closes the publisher
func (p *Publisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	p.closed = true

	if p.rabbitMQ != nil {
		return p.rabbitMQ.Close()
	}
	return nil
}

// HealthCheck checks if the publisher is healthy
func (p *Publisher) HealthCheck() error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.closed {
		return fmt.Errorf("publisher is closed")
	}

	if p.rabbitMQ == nil {
		return fmt.Errorf("rabbitmq client not initialized")
	}

	if !p.rabbitMQ.IsConnected() {
		return fmt.Errorf("rabbitmq not connected")
	}

	return nil
}

// GetMetrics returns publisher metrics
func (p *Publisher) GetMetrics() map[string]interface{} {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return map[string]interface{}{
		"publish_count": p.publishCount,
		"failure_count": p.failureCount,
		"is_connected":  p.rabbitMQ.IsConnected(),
	}
}

// validateEvent validates event before publishing
func (p *Publisher) validateEvent(event *Event) error {
	if event.Type == "" {
		return fmt.Errorf("event type is required")
	}
	if event.Source == "" {
		return fmt.Errorf("event source is required")
	}
	if event.Data == nil {
		event.Data = make(map[string]interface{})
	}
	if event.Metadata == nil {
		event.Metadata = make(map[string]interface{})
	}

	if !IsValidEventType(event.Type) {
		return fmt.Errorf("invalid event type format: %s", event.Type)
	}

	if !IsValidSource(event.Source) {
		return fmt.Errorf("invalid event source: %s", event.Source)
	}

	return nil
}

package events

import (
	"context"
	"fmt"
	"time"

	"github.com/sirupsen/logrus"
)

// Consumer handles event consumption from RabbitMQ with improved error handling and retry logic
type Consumer struct {
	rabbitMQ *RabbitMQClient
	logger   *logrus.Logger
}

// EventHandler defines the interface for handling events
type EventHandler interface {
	HandleEvent(ctx context.Context, event *Event) error
}

// EventHandlerFunc is a function type that implements EventHandler
type EventHandlerFunc func(ctx context.Context, event *Event) error

func (f EventHandlerFunc) HandleEvent(ctx context.Context, event *Event) error {
	return f(ctx, event)
}

// NewConsumer creates a new event consumer
func NewConsumer(rabbitMQURL string, logger *logrus.Logger) (*Consumer, error) {
	config := RabbitMQConfig{
		URL:            rabbitMQURL,
		ReconnectDelay: 5 * time.Second,
		MaxRetries:     5,
		Logger:         logger,
	}

	rabbitMQ, err := NewRabbitMQClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create RabbitMQ client: %w", err)
	}

	return &Consumer{
		rabbitMQ: rabbitMQ,
		logger:   logger,
	}, nil
}

// ConsumeEvents starts consuming events from RabbitMQ
func (c *Consumer) ConsumeEvents(ctx context.Context, queueName string, eventTypes []string, handler EventHandler) error {
	return c.rabbitMQ.ConsumeEvents(ctx, queueName, eventTypes, handler)
}

// ConsumeUserEvents consumes user-related events
func (c *Consumer) ConsumeUserEvents(ctx context.Context, handler EventHandler) error {
	eventTypes := []string{
		EventTypeUserCreated,
		EventTypeUserUpdated,
		EventTypeUserDeleted,
		EventTypeUserVerified,
		EventTypeUserBanned,
		EventTypeUserUnbanned,
		EventTypeUserFollowed,
		EventTypeUserUnfollowed,
	}
	return c.ConsumeEvents(ctx, "user-events", eventTypes, handler)
}

// ConsumeBookingEvents consumes booking-related events
func (c *Consumer) ConsumeBookingEvents(ctx context.Context, handler EventHandler) error {
	eventTypes := []string{
		EventTypeBookingCreated,
		EventTypeBookingConfirmed,
		EventTypeBookingCancelled,
		EventTypeBookingCompleted,
		EventTypeBookingCheckIn,
		EventTypeBookingCheckOut,
		EventTypeBookingRated,
	}
	return c.ConsumeEvents(ctx, "booking-events", eventTypes, handler)
}

// ConsumeVenueEvents consumes venue-related events
func (c *Consumer) ConsumeVenueEvents(ctx context.Context, handler EventHandler) error {
	eventTypes := []string{
		EventTypeVenueCreated,
		EventTypeVenueUpdated,
		EventTypeVenueDeleted,
		EventTypeVenueVerified,
		EventTypeGroundCreated,
		EventTypeGroundUpdated,
		EventTypeGroundDeleted,
		EventTypeSlotCreated,
		EventTypeSlotUpdated,
		EventTypeSlotReserved,
		EventTypeSlotReleased,
	}
	return c.ConsumeEvents(ctx, "venue-events", eventTypes, handler)
}

// ConsumeTeamEvents consumes team-related events
func (c *Consumer) ConsumeTeamEvents(ctx context.Context, handler EventHandler) error {
	eventTypes := []string{
		EventTypeTeamCreated,
		EventTypeTeamUpdated,
		EventTypeTeamDeleted,
		EventTypeTeamMemberAdded,
		EventTypeTeamMemberRemoved,
		EventTypeTeamInvited,
		EventTypeTeamChallengeCreated,
		EventTypeTeamChallengeAccepted,
		EventTypeTeamChallengeRejected,
	}
	return c.ConsumeEvents(ctx, "team-events", eventTypes, handler)
}

// ConsumePaymentEvents consumes payment-related events
func (c *Consumer) ConsumePaymentEvents(ctx context.Context, handler EventHandler) error {
	eventTypes := []string{
		EventTypePaymentInitiated,
		EventTypePaymentCompleted,
		EventTypePaymentFailed,
		EventTypePaymentRefunded,
	}
	return c.ConsumeEvents(ctx, "payment-events", eventTypes, handler)
}

// ConsumeNotificationEvents consumes notification-related events
func (c *Consumer) ConsumeNotificationEvents(ctx context.Context, handler EventHandler) error {
	eventTypes := []string{
		EventTypeNotificationSent,
		EventTypeNotificationDelivered,
		EventTypeNotificationFailed,
		EventTypeNotificationRead,
	}
	return c.ConsumeEvents(ctx, "notification-events", eventTypes, handler)
}

// ConsumeSystemEvents consumes system-related events
func (c *Consumer) ConsumeSystemEvents(ctx context.Context, handler EventHandler) error {
	eventTypes := []string{
		EventTypeSystemMaintenance,
		EventTypeSystemAlert,
		EventTypeSystemError,
	}
	return c.ConsumeEvents(ctx, "system-events", eventTypes, handler)
}

// Close closes the consumer connection
func (c *Consumer) Close() error {
	if c.rabbitMQ != nil {
		return c.rabbitMQ.Close()
	}
	return nil
}

// HealthCheck checks if the consumer is healthy
func (c *Consumer) HealthCheck() error {
	if c.rabbitMQ == nil {
		return fmt.Errorf("consumer not initialized")
	}
	return nil
}

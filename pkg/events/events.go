package events

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

// RabbitMQClient provides a robust, production-ready RabbitMQ client
type RabbitMQClient struct {
	conn            *amqp091.Connection
	channel         *amqp091.Channel
	url             string
	logger          *logrus.Logger
	reconnectMutex  sync.RWMutex
	reconnectDelay  time.Duration
	maxRetries      int
	exchanges       map[string]ExchangeConfig
	queues          map[string]QueueConfig
	shutdownChan    chan struct{}
	isConnected     bool
	connectionMutex sync.RWMutex
	closeOnce       sync.Once
}

// ExchangeConfig holds exchange configuration
type ExchangeConfig struct {
	Name       string
	Type       string
	Durable    bool
	AutoDelete bool
	Internal   bool
	NoWait     bool
	Args       amqp091.Table
}

// QueueConfig holds queue configuration
type QueueConfig struct {
	Name       string
	Durable    bool
	AutoDelete bool
	Exclusive  bool
	NoWait     bool
	Args       amqp091.Table
}

// RabbitMQConfig holds configuration for RabbitMQ client
type RabbitMQConfig struct {
	URL            string
	ReconnectDelay time.Duration
	MaxRetries     int
	Logger         *logrus.Logger
	PrefetchCount  int
	PrefetchSize   int
}

// NewRabbitMQClient creates a new RabbitMQ client with proper error handling and reconnection
func NewRabbitMQClient(config RabbitMQConfig) (*RabbitMQClient, error) {
	if config.Logger == nil {
		config.Logger = logrus.New()
	}
	if config.ReconnectDelay == 0 {
		config.ReconnectDelay = 5 * time.Second
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 5
	}
	if config.PrefetchCount == 0 {
		config.PrefetchCount = 1
	}

	client := &RabbitMQClient{
		url:            config.URL,
		logger:         config.Logger,
		reconnectDelay: config.ReconnectDelay,
		maxRetries:     config.MaxRetries,
		exchanges:      make(map[string]ExchangeConfig),
		queues:         make(map[string]QueueConfig),
		shutdownChan:   make(chan struct{}),
		isConnected:    false,
	}

	if err := client.connect(config.PrefetchCount, config.PrefetchSize); err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	// Start reconnection monitoring
	go client.monitorConnection(config.PrefetchCount, config.PrefetchSize)

	return client, nil
}

// connect establishes connection to RabbitMQ
func (c *RabbitMQClient) connect(prefetchCount, prefetchSize int) error {
	c.reconnectMutex.Lock()
	defer c.reconnectMutex.Unlock()

	conn, err := amqp091.Dial(c.url)
	if err != nil {
		return fmt.Errorf("failed to dial RabbitMQ: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("failed to open channel: %w", err)
	}

	// Set QoS
	if err := channel.Qos(prefetchCount, prefetchSize, false); err != nil {
		channel.Close()
		conn.Close()
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	// Close old connection if exists
	if c.conn != nil {
		c.conn.Close()
	}
	if c.channel != nil {
		c.channel.Close()
	}

	c.conn = conn
	c.channel = channel
	c.setConnected(true)

	c.logger.Info("Connected to RabbitMQ successfully")
	return nil
}

// monitorConnection monitors the connection and reconnects if needed
func (c *RabbitMQClient) monitorConnection(prefetchCount, prefetchSize int) {
	for {
		select {
		case <-c.shutdownChan:
			c.logger.Info("Stopping connection monitor")
			return
		case err := <-c.conn.NotifyClose(make(chan *amqp091.Error)):
			if err != nil {
				c.logger.WithError(err).Warn("RabbitMQ connection lost, attempting to reconnect...")
			}
			c.setConnected(false)
			c.reconnect(prefetchCount, prefetchSize)
		}
	}
}

// reconnect attempts to reconnect to RabbitMQ
func (c *RabbitMQClient) reconnect(prefetchCount, prefetchSize int) {
	for i := 0; i < c.maxRetries; i++ {
		select {
		case <-c.shutdownChan:
			return
		default:
		}

		time.Sleep(c.reconnectDelay)

		if err := c.connect(prefetchCount, prefetchSize); err != nil {
			c.logger.WithError(err).Errorf("Reconnection attempt %d/%d failed", i+1, c.maxRetries)
			continue
		}

		// Re-declare exchanges and queues
		if err := c.redeclareTopology(); err != nil {
			c.logger.WithError(err).Error("Failed to redeclare topology")
			c.setConnected(false)
			continue
		}

		c.logger.Info("Successfully reconnected to RabbitMQ")
		return
	}

	c.logger.Error("Failed to reconnect to RabbitMQ after maximum retries")
}

// redeclareTopology redeclares all exchanges and queues after reconnection
func (c *RabbitMQClient) redeclareTopology() error {
	// Redeclare exchanges
	for name, config := range c.exchanges {
		if err := c.declareExchange(config); err != nil {
			return fmt.Errorf("failed to redeclare exchange %s: %w", name, err)
		}
	}

	// Redeclare queues
	for name, config := range c.queues {
		if _, err := c.declareQueue(config); err != nil {
			return fmt.Errorf("failed to redeclare queue %s: %w", name, err)
		}
	}

	return nil
}

// DeclareExchange declares an exchange with custom configuration
func (c *RabbitMQClient) DeclareExchange(config ExchangeConfig) error {
	c.reconnectMutex.RLock()
	defer c.reconnectMutex.RUnlock()

	if err := c.declareExchange(config); err != nil {
		return err
	}

	// Store config for reconnection
	c.exchanges[config.Name] = config
	return nil
}

// declareExchange internal method without storing config
func (c *RabbitMQClient) declareExchange(config ExchangeConfig) error {
	if c.channel == nil {
		return fmt.Errorf("channel not available")
	}

	err := c.channel.ExchangeDeclare(
		config.Name,
		config.Type,
		config.Durable,
		config.AutoDelete,
		config.Internal,
		config.NoWait,
		config.Args,
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange %s: %w", config.Name, err)
	}

	return nil
}

// DeclareQueue declares a queue with custom configuration
func (c *RabbitMQClient) DeclareQueue(config QueueConfig) (amqp091.Queue, error) {
	c.reconnectMutex.RLock()
	defer c.reconnectMutex.RUnlock()

	queue, err := c.declareQueue(config)
	if err != nil {
		return amqp091.Queue{}, err
	}

	// Store config for reconnection
	c.queues[config.Name] = config
	return queue, nil
}

// declareQueue internal method without storing config
func (c *RabbitMQClient) declareQueue(config QueueConfig) (amqp091.Queue, error) {
	if c.channel == nil {
		return amqp091.Queue{}, fmt.Errorf("channel not available")
	}

	queue, err := c.channel.QueueDeclare(
		config.Name,
		config.Durable,
		config.AutoDelete,
		config.Exclusive,
		config.NoWait,
		config.Args,
	)
	if err != nil {
		return amqp091.Queue{}, fmt.Errorf("failed to declare queue %s: %w", config.Name, err)
	}

	return queue, nil
}

// BindQueue binds a queue to an exchange
func (c *RabbitMQClient) BindQueue(queueName, exchange, routingKey string, args amqp091.Table) error {
	c.reconnectMutex.RLock()
	defer c.reconnectMutex.RUnlock()

	if c.channel == nil {
		return fmt.Errorf("channel not available")
	}

	return c.channel.QueueBind(
		queueName,
		routingKey,
		exchange,
		false,
		args,
	)
}

// PublishEvent publishes an event with proper error handling and retry logic
func (c *RabbitMQClient) PublishEvent(ctx context.Context, event *Event) error {
	eventBody, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	exchange := GetExchangeForEventType(event.Type)

	msg := amqp091.Publishing{
		ContentType:  "application/json",
		Body:         eventBody,
		Timestamp:    event.Timestamp,
		MessageId:    event.ID,
		DeliveryMode: amqp091.Persistent,
		Headers: amqp091.Table{
			"event_type": event.Type,
			"source":     event.Source,
			"version":    event.Version,
		},
	}

	// Retry logic with exponential backoff
	backoff := c.reconnectDelay
	for i := 0; i < c.maxRetries; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if !c.IsConnected() {
			c.logger.Debug("Waiting for connection to be established...")
			time.Sleep(backoff)
			backoff *= 2
			continue
		}

		c.reconnectMutex.RLock()
		err = c.channel.PublishWithContext(
			ctx,
			exchange,
			event.Type,
			true,  // mandatory
			false, // immediate
			msg,
		)
		c.reconnectMutex.RUnlock()

		if err == nil {
			c.logger.WithFields(logrus.Fields{
				"event_id":   event.ID,
				"event_type": event.Type,
				"source":     event.Source,
				"exchange":   exchange,
			}).Debug("Event published successfully")
			return nil
		}

		c.logger.WithError(err).Warnf("Failed to publish event, attempt %d/%d", i+1, c.maxRetries)
		time.Sleep(backoff)
		backoff *= 2
	}

	return fmt.Errorf("failed to publish event after %d attempts: %w", c.maxRetries, err)
}

// ConsumeEvents starts consuming events from a queue
func (c *RabbitMQClient) ConsumeEvents(ctx context.Context, queueName string, eventTypes []string, handler EventHandler) error {
	// Declare dead letter exchange and queue
	dlxName := "dlx.events"
	dlqName := "dlq.events"

	if err := c.DeclareExchange(ExchangeConfig{
		Name:    dlxName,
		Type:    "topic",
		Durable: true,
	}); err != nil {
		return fmt.Errorf("failed to declare DLX: %w", err)
	}

	if _, err := c.DeclareQueue(QueueConfig{
		Name:    dlqName,
		Durable: true,
	}); err != nil {
		return fmt.Errorf("failed to declare DLQ: %w", err)
	}

	if err := c.BindQueue(dlqName, dlxName, "#", nil); err != nil {
		return fmt.Errorf("failed to bind DLQ: %w", err)
	}

	// Declare main queue with DLX
	args := amqp091.Table{
		"x-dead-letter-exchange":    dlxName,
		"x-dead-letter-routing-key": "failed.events",
		"x-message-ttl":             300000, // 5 minutes
	}

	queue, err := c.DeclareQueue(QueueConfig{
		Name:    queueName,
		Durable: true,
		Args:    args,
	})
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchanges
	for _, eventType := range eventTypes {
		exchange := GetExchangeForEventType(eventType)

		// Ensure exchange exists
		if err := c.DeclareExchange(ExchangeConfig{
			Name:    exchange,
			Type:    "topic",
			Durable: true,
		}); err != nil {
			return fmt.Errorf("failed to declare exchange %s: %w", exchange, err)
		}

		if err := c.BindQueue(queue.Name, exchange, eventType, nil); err != nil {
			return fmt.Errorf("failed to bind queue for event type %s: %w", eventType, err)
		}
	}

	// Start consuming
	c.reconnectMutex.RLock()
	msgs, err := c.channel.Consume(
		queue.Name,
		"",    // consumer tag
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	c.reconnectMutex.RUnlock()

	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	c.logger.WithFields(logrus.Fields{
		"queue":       queueName,
		"event_types": eventTypes,
	}).Info("Started consuming events")

	go c.processMessages(ctx, msgs, handler)

	return nil
}

// processMessages handles incoming messages
func (c *RabbitMQClient) processMessages(ctx context.Context, msgs <-chan amqp091.Delivery, handler EventHandler) {
	for {
		select {
		case <-ctx.Done():
			c.logger.Info("Stopping event consumer")
			return
		case msg, ok := <-msgs:
			if !ok {
				c.logger.Warn("Message channel closed, consumer will restart on reconnect")
				return
			}

			c.handleMessage(ctx, msg, handler)
		}
	}
}

// handleMessage processes a single message
func (c *RabbitMQClient) handleMessage(ctx context.Context, msg amqp091.Delivery, handler EventHandler) {
	var event Event
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		c.logger.WithError(err).Error("Failed to unmarshal event")
		msg.Nack(false, false) // Reject permanently
		return
	}

	// Add retry count to headers
	retryCount := getRetryCount(msg.Headers)
	msg.Headers["x-retry-count"] = retryCount + 1

	// Handle event with timeout
	handlerCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := handler.HandleEvent(handlerCtx, &event); err != nil {
		c.logger.WithFields(logrus.Fields{
			"event_id":    event.ID,
			"event_type":  event.Type,
			"error":       err,
			"retry_count": retryCount,
		}).Error("Failed to handle event")

		// Retry logic
		if retryCount < 3 {
			msg.Nack(false, true) // Requeue
		} else {
			msg.Nack(false, false) // Send to DLQ
		}
		return
	}

	// Acknowledge message
	if err := msg.Ack(false); err != nil {
		c.logger.WithError(err).Error("Failed to ack message")
		return
	}

	c.logger.WithFields(logrus.Fields{
		"event_id":   event.ID,
		"event_type": event.Type,
	}).Debug("Event processed successfully")
}

// IsConnected returns the connection status
func (c *RabbitMQClient) IsConnected() bool {
	c.connectionMutex.RLock()
	defer c.connectionMutex.RUnlock()
	return c.isConnected
}

// setConnected sets the connection status
func (c *RabbitMQClient) setConnected(connected bool) {
	c.connectionMutex.Lock()
	defer c.connectionMutex.Unlock()
	c.isConnected = connected
}

// Close gracefully closes the RabbitMQ connection
func (c *RabbitMQClient) Close() error {
	var err error
	c.closeOnce.Do(func() {
		close(c.shutdownChan)

		c.reconnectMutex.Lock()
		defer c.reconnectMutex.Unlock()

		if c.channel != nil {
			if closeErr := c.channel.Close(); closeErr != nil {
				err = closeErr
			}
		}
		if c.conn != nil {
			if closeErr := c.conn.Close(); closeErr != nil && err == nil {
				err = closeErr
			}
		}
	})
	return err
}

// GetExchangeForEventType determines the appropriate exchange for an event type
func GetExchangeForEventType(eventType string) string {
	switch {
	case strings.HasPrefix(eventType, "user."):
		return "user.events"
	case strings.HasPrefix(eventType, "sport."):
		return "sport.events"
	case strings.HasPrefix(eventType, "venue."), strings.HasPrefix(eventType, "ground."), strings.HasPrefix(eventType, "slot."):
		return "venue.events"
	case strings.HasPrefix(eventType, "booking."):
		return "booking.events"
	case strings.HasPrefix(eventType, "payment."):
		return "payment.events"
	case strings.HasPrefix(eventType, "notification."):
		return "notification.events"
	case strings.HasPrefix(eventType, "team."):
		return "team.events"
	default:
		return "system.events"
	}
}

var defaultSource string

// SetDefaultSource sets a package-level default source for events published without explicit source.
func SetDefaultSource(src string) { defaultSource = src }

// getRetryCount extracts retry count from message headers
func getRetryCount(headers amqp091.Table) int {
	if headers == nil {
		return 0
	}
	if retryCount, ok := headers["x-retry-count"].(int); ok {
		return retryCount
	}
	if retryCount, ok := headers["x-retry-count"].(int32); ok {
		return int(retryCount)
	}
	return 0
}

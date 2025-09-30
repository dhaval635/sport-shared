package retry

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/sirupsen/logrus"
)

// RetryConfig holds retry configuration
type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	Multiplier  float64
	Jitter      bool
	Backoff     BackoffStrategy
}

// BackoffStrategy defines the backoff strategy
type BackoffStrategy int

const (
	// LinearBackoff increases delay linearly
	LinearBackoff BackoffStrategy = iota
	// ExponentialBackoff increases delay exponentially
	ExponentialBackoff
	// FixedBackoff uses fixed delay
	FixedBackoff
)

// RetryableFunc represents a function that can be retried
type RetryableFunc func() error

// RetryableFuncWithContext represents a function with context that can be retried
type RetryableFuncWithContext func(context.Context) error

// Retryer provides retry functionality
type Retryer struct {
	config RetryConfig
	logger *logrus.Logger
}

// NewRetryer creates a new retryer with default configuration
func NewRetryer(logger *logrus.Logger) *Retryer {
	return &Retryer{
		config: RetryConfig{
			MaxAttempts: 3,
			BaseDelay:   100 * time.Millisecond,
			MaxDelay:    5 * time.Second,
			Multiplier:  2.0,
			Jitter:      true,
			Backoff:     ExponentialBackoff,
		},
		logger: logger,
	}
}

// NewRetryerWithConfig creates a new retryer with custom configuration
func NewRetryerWithConfig(config RetryConfig, logger *logrus.Logger) *Retryer {
	return &Retryer{
		config: config,
		logger: logger,
	}
}

// Execute executes a function with retry logic
func (r *Retryer) Execute(fn RetryableFunc) error {
	return r.ExecuteWithContext(context.Background(), func(ctx context.Context) error {
		return fn()
	})
}

// ExecuteWithContext executes a function with context and retry logic
func (r *Retryer) ExecuteWithContext(ctx context.Context, fn RetryableFuncWithContext) error {
	var lastErr error
	
	for attempt := 1; attempt <= r.config.MaxAttempts; attempt++ {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		
		// Execute the function
		err := fn(ctx)
		if err == nil {
			if attempt > 1 {
				r.logger.WithFields(logrus.Fields{
					"attempt": attempt,
					"total_attempts": r.config.MaxAttempts,
				}).Info("Function succeeded after retry")
			}
			return nil
		}
		
		lastErr = err
		
		// Log the attempt
		r.logger.WithFields(logrus.Fields{
			"attempt": attempt,
			"max_attempts": r.config.MaxAttempts,
			"error": err.Error(),
		}).Warn("Function failed, retrying...")
		
		// Don't wait after the last attempt
		if attempt == r.config.MaxAttempts {
			break
		}
		
		// Calculate delay
		delay := r.calculateDelay(attempt)
		
		// Wait with context cancellation support
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			// Continue to next attempt
		}
	}
	
	r.logger.WithFields(logrus.Fields{
		"max_attempts": r.config.MaxAttempts,
		"last_error": lastErr.Error(),
	}).Error("Function failed after all retry attempts")
	
	return fmt.Errorf("function failed after %d attempts: %w", r.config.MaxAttempts, lastErr)
}

// ExecuteWithResult executes a function that returns a result with retry logic (no generics for broad Go compatibility)
func (r *Retryer) ExecuteWithResult(fn func() (interface{}, error)) (interface{}, error) {
    var result interface{}
    var lastErr error
    for attempt := 1; attempt <= r.config.MaxAttempts; attempt++ {
        res, err := fn()
        if err == nil {
            if attempt > 1 {
                r.logger.WithFields(logrus.Fields{
                    "attempt": attempt,
                    "total_attempts": r.config.MaxAttempts,
                }).Info("Function succeeded after retry")
            }
            return res, nil
        }
        lastErr = err
        r.logger.WithFields(logrus.Fields{
            "attempt": attempt,
            "max_attempts": r.config.MaxAttempts,
            "error": err.Error(),
        }).Warn("Function failed, retrying...")
        if attempt == r.config.MaxAttempts { break }
        time.Sleep(r.calculateDelay(attempt))
    }
    r.logger.WithFields(logrus.Fields{
        "max_attempts": r.config.MaxAttempts,
        "last_error": lastErr.Error(),
    }).Error("Function failed after all retry attempts")
    return result, fmt.Errorf("function failed after %d attempts: %w", r.config.MaxAttempts, lastErr)
}

// ExecuteWithResultAndContext is a non-generic variant with context.
func (r *Retryer) ExecuteWithResultAndContext(ctx context.Context, fn func(context.Context) (interface{}, error)) (interface{}, error) {
    var result interface{}
    var lastErr error
    for attempt := 1; attempt <= r.config.MaxAttempts; attempt++ {
        select { case <-ctx.Done(): return result, ctx.Err(); default: }
        res, err := fn(ctx)
        if err == nil {
            if attempt > 1 {
                r.logger.WithFields(logrus.Fields{"attempt": attempt, "total_attempts": r.config.MaxAttempts}).Info("Function succeeded after retry")
            }
            return res, nil
        }
        lastErr = err
        r.logger.WithFields(logrus.Fields{"attempt": attempt, "max_attempts": r.config.MaxAttempts, "error": err.Error()}).Warn("Function failed, retrying...")
        if attempt == r.config.MaxAttempts { break }
        delay := r.calculateDelay(attempt)
        select { case <-ctx.Done(): return result, ctx.Err(); case <-time.After(delay): }
    }
    r.logger.WithFields(logrus.Fields{"max_attempts": r.config.MaxAttempts, "last_error": lastErr.Error()}).Error("Function failed after all retry attempts")
    return result, fmt.Errorf("function failed after %d attempts: %w", r.config.MaxAttempts, lastErr)
}

// calculateDelay calculates the delay for the given attempt
func (r *Retryer) calculateDelay(attempt int) time.Duration {
	var delay time.Duration
	
	switch r.config.Backoff {
	case LinearBackoff:
		delay = r.config.BaseDelay * time.Duration(attempt)
	case ExponentialBackoff:
		delay = time.Duration(float64(r.config.BaseDelay) * math.Pow(r.config.Multiplier, float64(attempt-1)))
	case FixedBackoff:
		delay = r.config.BaseDelay
	default:
		delay = r.config.BaseDelay
	}
	
	// Apply maximum delay limit
	if delay > r.config.MaxDelay {
		delay = r.config.MaxDelay
	}
	
	// Apply jitter if enabled
	if r.config.Jitter {
		// Add random jitter (±25% of the delay)
		jitter := time.Duration(float64(delay) * 0.25 * (2*math.Mod(float64(time.Now().UnixNano()), 1.0) - 1))
		delay += jitter
		
		// Ensure delay is not negative
		if delay < 0 {
			delay = r.config.BaseDelay
		}
	}
	
	return delay
}

// RetryableError represents an error that can be retried
type RetryableError struct {
	Err      error
	Retryable bool
}

func (e *RetryableError) Error() string {
	return e.Err.Error()
}

func (e *RetryableError) Unwrap() error {
	return e.Err
}

// NewRetryableError creates a new retryable error
func NewRetryableError(err error) *RetryableError {
	return &RetryableError{
		Err:       err,
		Retryable: true,
	}
}

// NewNonRetryableError creates a new non-retryable error
func NewNonRetryableError(err error) *RetryableError {
	return &RetryableError{
		Err:       err,
		Retryable: false,
	}
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if retryableErr, ok := err.(*RetryableError); ok {
		return retryableErr.Retryable
	}
	
	// Default to retryable for unknown errors
	return true
}

// RetryCondition defines a condition for retrying
type RetryCondition func(error) bool

// ExecuteWithCondition executes a function with custom retry condition
func (r *Retryer) ExecuteWithCondition(fn RetryableFunc, condition RetryCondition) error {
	var lastErr error
	
	for attempt := 1; attempt <= r.config.MaxAttempts; attempt++ {
		err := fn()
		if err == nil {
			if attempt > 1 {
				r.logger.WithFields(logrus.Fields{
					"attempt": attempt,
					"total_attempts": r.config.MaxAttempts,
				}).Info("Function succeeded after retry")
			}
			return nil
		}
		
		lastErr = err
		
		// Check if error is retryable
		if !condition(err) {
			r.logger.WithFields(logrus.Fields{
				"attempt": attempt,
				"error": err.Error(),
			}).Warn("Error is not retryable, stopping")
			break
		}
		
		// Log the attempt
		r.logger.WithFields(logrus.Fields{
			"attempt": attempt,
			"max_attempts": r.config.MaxAttempts,
			"error": err.Error(),
		}).Warn("Function failed, retrying...")
		
		// Don't wait after the last attempt
		if attempt == r.config.MaxAttempts {
			break
		}
		
		// Calculate delay
		delay := r.calculateDelay(attempt)
		time.Sleep(delay)
	}
	
	r.logger.WithFields(logrus.Fields{
		"max_attempts": r.config.MaxAttempts,
		"last_error": lastErr.Error(),
	}).Error("Function failed after all retry attempts")
	
	return fmt.Errorf("function failed after %d attempts: %w", r.config.MaxAttempts, lastErr)
}

// CircuitBreaker provides circuit breaker functionality
type CircuitBreaker struct {
	maxFailures int
	resetTimeout time.Duration
	state       CircuitState
	failures    int
	lastFailure time.Time
}

// CircuitState represents the state of the circuit breaker
type CircuitState int

const (
	// CircuitClosed means the circuit is closed and requests are allowed
	CircuitClosed CircuitState = iota
	// CircuitOpen means the circuit is open and requests are blocked
	CircuitOpen
	// CircuitHalfOpen means the circuit is half-open and testing requests
	CircuitHalfOpen
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        CircuitClosed,
		failures:     0,
	}
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(fn RetryableFunc) error {
	if !cb.canExecute() {
		return fmt.Errorf("circuit breaker is open")
	}
	
	err := fn()
	cb.recordResult(err)
	return err
}

func (cb *CircuitBreaker) canExecute() bool {
	switch cb.state {
	case CircuitClosed:
		return true
	case CircuitOpen:
		if time.Since(cb.lastFailure) > cb.resetTimeout {
			cb.state = CircuitHalfOpen
			return true
		}
		return false
	case CircuitHalfOpen:
		return true
	default:
		return false
	}
}

func (cb *CircuitBreaker) recordResult(err error) {
	if err != nil {
		cb.failures++
		cb.lastFailure = time.Now()
		
		if cb.failures >= cb.maxFailures {
			cb.state = CircuitOpen
		}
	} else {
		cb.failures = 0
		cb.state = CircuitClosed
	}
}

// GetState returns the current state of the circuit breaker
func (cb *CircuitBreaker) GetState() CircuitState {
	return cb.state
}

// GetFailures returns the current failure count
func (cb *CircuitBreaker) GetFailures() int {
	return cb.failures
}

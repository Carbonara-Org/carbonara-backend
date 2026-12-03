package resilience

import (
	"errors"
	"sync"
	"time"
)

// CircuitState represents the state of the circuit breaker
type CircuitState int

const (
	// StateClosed allows requests through
	StateClosed CircuitState = iota
	// StateOpen blocks requests
	StateOpen
	// StateHalfOpen allows limited requests through to test recovery
	StateHalfOpen
)

var (
	// ErrCircuitOpen is returned when the circuit breaker is open
	ErrCircuitOpen = errors.New("circuit breaker sedang terbuka")
	// ErrTooManyRequests is returned when too many requests are made in half-open state
	ErrTooManyRequests = errors.New("terlalu banyak permintaan")
)

// CircuitBreakerConfig configures the circuit breaker
type CircuitBreakerConfig struct {
	Name         string
	MaxRequests  uint32
	Interval     time.Duration
	Timeout      time.Duration
	FailureRatio float64
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	config       CircuitBreakerConfig
	state        CircuitState
	failures     uint32
	successes    uint32
	requests     uint32
	lastFailTime time.Time
	mu           sync.RWMutex
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	return &CircuitBreaker{
		config: config,
		state:  StateClosed,
	}
}

// Execute runs the given function with circuit breaker protection
func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// Check if circuit is open and timeout has elapsed
	if cb.state == StateOpen {
		if time.Since(cb.lastFailTime) > cb.config.Timeout {
			cb.state = StateHalfOpen
			cb.requests = 0
			cb.failures = 0
			cb.successes = 0
		} else {
			return ErrCircuitOpen
		}
	}

	// Check if too many requests in half-open state
	if cb.state == StateHalfOpen && cb.requests >= cb.config.MaxRequests {
		return ErrTooManyRequests
	}

	cb.requests++

	// Execute the function
	err := fn()

	if err != nil {
		cb.failures++
		cb.lastFailTime = time.Now()

		// Check if failure ratio exceeds threshold
		if cb.requests >= cb.config.MaxRequests {
			ratio := float64(cb.failures) / float64(cb.requests)
			if ratio >= cb.config.FailureRatio {
				cb.state = StateOpen
			}
		}
		return err
	}

	cb.successes++

	// Reset to closed state after successful requests in half-open
	if cb.state == StateHalfOpen && cb.successes >= cb.config.MaxRequests {
		cb.state = StateClosed
		cb.requests = 0
		cb.failures = 0
		cb.successes = 0
	}

	return nil
}

// State returns the current circuit state
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

package breaker

import (
	"errors"
	"sync"
	"time"

	"cachepilot/internal/clock"
)

var ErrOpen = errors.New("breaker: origin circuit is open")

type State string

const (
	Closed   State = "closed"
	Open     State = "open"
	HalfOpen State = "half_open"
)

type Config struct {
	Failures int
	OpenFor  time.Duration
}
type Breaker struct {
	mu       sync.Mutex
	clock    clock.Clock
	config   Config
	state    State
	failures int
	opened   time.Time
	probing  bool
}

func New(config Config, c clock.Clock) *Breaker {
	if config.Failures < 1 {
		config.Failures = 3
	}
	if config.OpenFor <= 0 {
		config.OpenFor = 10 * time.Second
	}
	if c == nil {
		c = clock.System()
	}
	return &Breaker{clock: c, config: config, state: Closed}
}
func (b *Breaker) Allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == Open && !b.clock.Now().Before(b.opened.Add(b.config.OpenFor)) {
		b.state = HalfOpen
		b.probing = false
	}
	if b.state == Open || (b.state == HalfOpen && b.probing) {
		return ErrOpen
	}
	if b.state == HalfOpen {
		b.probing = true
	}
	return nil
}
func (b *Breaker) Success() {
	b.mu.Lock()
	b.state = Closed
	b.failures = 0
	b.probing = false
	b.mu.Unlock()
}
func (b *Breaker) Failure() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.probing = false
	b.failures++
	if b.state == HalfOpen || b.failures >= b.config.Failures {
		b.state = Open
		b.opened = b.clock.Now()
	}
}

type Snapshot struct {
	State    State     `json:"state"`
	Failures int       `json:"failures"`
	Opened   time.Time `json:"opened_at,omitempty"`
}

func (b *Breaker) Snapshot() Snapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	return Snapshot{b.state, b.failures, b.opened}
}

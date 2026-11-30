package resilience

import (
	"context"
	"errors"
	"time"

	"github.com/sony/gobreaker/v2"
)

type State = gobreaker.State

const (
	StateClosed   State = gobreaker.StateClosed
	StateHalfOpen State = gobreaker.StateHalfOpen
	StateOpen     State = gobreaker.StateOpen
)

var (
	ErrOpenState       = gobreaker.ErrOpenState
	ErrTooManyRequests = gobreaker.ErrTooManyRequests
)

type Config struct {
	Name          string
	MaxRequests   uint32
	Interval      time.Duration
	Timeout       time.Duration
	MinRequests   uint32
	FailureRatio  float64
	OnStateChange func(name string, from State, to State)
	OnResult      func(name, result string)
	IsExcluded    func(err error) bool
}

func DefaultConfig(name string) Config {
	return Config{
		Name:         name,
		MaxRequests:  3,
		Interval:     60 * time.Second,
		Timeout:      30 * time.Second,
		MinRequests:  5,
		FailureRatio: 0.5,
		IsExcluded:   isCallerContextError,
	}
}

type CircuitBreaker struct {
	name     string
	cb       *gobreaker.CircuitBreaker[any]
	onResult func(name, result string)
}

func NewCircuitBreaker(cfg Config) *CircuitBreaker {
	cfg = normalizeConfig(cfg)
	settings := settingsFor(cfg)
	return &CircuitBreaker{
		name:     cfg.Name,
		cb:       gobreaker.NewCircuitBreaker[any](settings),
		onResult: cfg.OnResult,
	}
}

func normalizeConfig(cfg Config) Config {
	if cfg.MaxRequests == 0 {
		cfg.MaxRequests = 3
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 60 * time.Second
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.MinRequests == 0 {
		cfg.MinRequests = 5
	}
	if cfg.FailureRatio <= 0 {
		cfg.FailureRatio = 0.5
	}
	if cfg.IsExcluded == nil {
		cfg.IsExcluded = isCallerContextError
	}
	return cfg
}

func settingsFor(cfg Config) gobreaker.Settings {
	return gobreaker.Settings{
		Name:          cfg.Name,
		MaxRequests:   cfg.MaxRequests,
		Interval:      cfg.Interval,
		Timeout:       cfg.Timeout,
		ReadyToTrip:   readyToTrip(cfg.MinRequests, cfg.FailureRatio),
		OnStateChange: cfg.OnStateChange,
		IsExcluded:    cfg.IsExcluded,
	}
}

func readyToTrip(minRequests uint32, failureRatio float64) func(gobreaker.Counts) bool {
	return func(counts gobreaker.Counts) bool {
		if counts.Requests < minRequests {
			return false
		}
		return float64(counts.TotalFailures)/float64(counts.Requests) >= failureRatio
	}
}

func isCallerContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (b *CircuitBreaker) Name() string {
	return b.name
}

func (b *CircuitBreaker) State() State {
	return b.cb.State()
}

func (b *CircuitBreaker) Counts() gobreaker.Counts {
	return b.cb.Counts()
}

func (b *CircuitBreaker) Execute(fn func() (any, error)) (any, error) {
	value, err := b.cb.Execute(fn)
	b.observeResult(err)
	return value, err
}

func (b *CircuitBreaker) ExecuteVoid(fn func() error) error {
	_, err := b.cb.Execute(func() (any, error) {
		return nil, fn()
	})
	b.observeResult(err)
	return err
}

func (b *CircuitBreaker) observeResult(err error) {
	if b.onResult == nil {
		return
	}
	result := "success"
	if errors.Is(err, ErrOpenState) || errors.Is(err, ErrTooManyRequests) {
		result = "rejected"
	} else if err != nil {
		result = "failure"
	}
	b.onResult(b.name, result)
}

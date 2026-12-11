package msteams

import (
	"fmt"
	"time"
)

// WithRetryCount sets additional attempts; zero disables retries.
func WithRetryCount(count int) ClientOption {
	return func(o *options) error {
		if count < 0 || count > 99 {
			return fmt.Errorf("retry count must be between 0 and 99: %w", ErrInvalidOption)
		}
		o.requestPolicy.MaxAttempts = count + 1
		return nil
	}
}
func WithRetryWaitTime(delay time.Duration) ClientOption {
	return func(o *options) error {
		if delay <= 0 {
			return ErrInvalidOption
		}
		o.requestPolicy.BaseDelay = delay
		return nil
	}
}
func WithRetryMaxWaitTime(delay time.Duration) ClientOption {
	return func(o *options) error {
		if delay <= 0 {
			return ErrInvalidOption
		}
		o.requestPolicy.MaxDelay = delay
		return nil
	}
}

// WithTotalRetryDuration bounds authentication, queueing, attempts and backoff.
func WithTotalRetryDuration(duration time.Duration) ClientOption {
	return func(o *options) error {
		if duration <= 0 {
			return ErrInvalidOption
		}
		o.requestPolicy.Timeout = duration
		return nil
	}
}

// WithMinimumRequestInterval spaces shared API attempt reservations. Zero disables pacing.
func WithMinimumRequestInterval(interval time.Duration) ClientOption {
	return func(o *options) error {
		if interval < 0 {
			return ErrInvalidOption
		}
		o.requestPolicy.MinimumInterval = interval
		return nil
	}
}

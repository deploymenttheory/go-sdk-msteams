package client

import (
	"context"

	"github.com/go-resty/resty/v2"
)

// DoExpected executes through the injected transport and checks the endpoint's
// successful status codes. Transport and decoding errors retain their original
// response and identity; unexpected is the service's existing status error.
// It performs no additional reads, retries or response projection.
func DoExpected(ctx context.Context, transport Client, request Request, result any, unexpected error, statuses ...int) (*resty.Response, error) {
	if err := CheckContext(ctx); err != nil {
		return nil, err
	}
	if transport == nil {
		return nil, ErrClosed
	}
	if unexpected == nil {
		unexpected = ErrDecode
	}
	response, err := transport.Do(ctx, request, result)
	if err != nil {
		return response, err
	}
	for _, status := range statuses {
		if response != nil && response.StatusCode() == status {
			return response, nil
		}
	}
	return response, unexpected
}

// CheckContext validates a caller context without starting an operation or I/O.
func CheckContext(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return ctx.Err()
}

// ValidateBackend checks the bound backend and local session without acquiring
// credentials or sending a request. Lazy pager constructors use this same check.
func (s *Scope) ValidateBackend(backend Backend) error {
	if s == nil || s.session == nil {
		return ErrClosed
	}
	if s.backend != backend {
		return ErrDestination
	}
	_, err := s.session.Info()
	return err
}

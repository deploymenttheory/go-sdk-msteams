package client

import "context"

type unavailableClient struct{}

func (unavailableClient) NewRequest(ctx context.Context) *RequestBuilder { return NewRequest(ctx, nil) }

// Ensure normalizes missing injected dependencies during construction.
func Ensure(backend Client) Client {
	if backend == nil {
		return unavailableClient{}
	}
	return backend
}

package client

import "context"

// ServiceClient is a bound service dependency. Its zero value represents an unavailable
// client, so resource operations need no transport-readiness checks.
type ServiceClient struct{ client Client }

func NewServiceClient(backend Client) ServiceClient { return ServiceClient{client: backend} }

func (b ServiceClient) NewRequest(ctx context.Context) *RequestBuilder {
	if b.client == nil {
		return NewRequest(ctx, nil)
	}
	return b.client.NewRequest(ctx)
}

// Underlying preserves adapter reuse when service dependencies are forwarded.
func (b ServiceClient) Underlying() Client { return b.client }

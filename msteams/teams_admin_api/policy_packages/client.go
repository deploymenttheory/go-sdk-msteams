package policypackages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

// packageClient binds the policy packaging protocol to the generated ConfigAPI client.
type packageClient struct {
	scope   *client.Scope
	backend *configapi.Client
}

// NewRequest binds a request to the policy package routes and their authentication mode.
func (c *packageClient) NewRequest(ctx context.Context) *client.RequestBuilder {
	return client.NewRequest(ctx, c.execute)
}

// execute checks the mode and destination before discovery and preserves native operation receipts.
func (c *packageClient) execute(ctx context.Context, request client.Request, result any) (*resty.Response, error) {
	if err := client.CheckContext(ctx); err != nil {
		return nil, err
	}
	if c == nil {
		return nil, client.ErrClosed
	}
	info, err := c.scope.Info()
	if err != nil {
		return nil, err
	}
	environment, err := c.scope.Environment()
	if err != nil {
		return nil, err
	}
	if info.Mode == auth.Application {
		switch environment.Name {
		case "commercial", "gcc", "gcch", "dod":
			return nil, client.ErrAuthenticationMode
		}
	}
	segments := make([]string, len(request.Path))
	for i, part := range request.Path {
		segments[i] = strings.ReplaceAll(url.QueryEscape(part), "+", "%20")
	}
	request.URL = environment.Endpoints.TeamsAdmin + "/" + strings.Join(segments, "/")
	request.Path = nil
	if err := c.scope.ValidateRequest(request); err != nil {
		return nil, err
	}
	response, err := c.backend.NewRequest(ctx).SetHeaders(request.Header).
		SetBody(request.Body).SetResult(result).Execute(request.Method, request.URL)
	operation := response != nil && response.Request != nil && response.Request.Method == request.Method && response.Request.URL == request.URL
	if !operation {
		if err != nil {
			return response, err
		}
		return response, ErrResponse
	}
	if err != nil {
		// A package mutation can carry a business receipt even on HTTP failure.
		if receipt, ok := result.(interface{ decodeFailure(*resty.Response) }); ok {
			receipt.decodeFailure(response)
		}
	}
	return response, err
}

// packageReceipt retains the typed body when an actual operation has a receipt.
type packageReceipt[T any] struct{ value *T }

// UnmarshalResponse decodes the business result and treats 204 as a bodyless receipt.
func (r *packageReceipt[T]) UnmarshalResponse(response *resty.Response) error {
	if response.StatusCode() == http.StatusNoContent {
		return nil
	}
	r.value = new(T)
	return json.Unmarshal(response.Bytes(), r.value)
}

// decodeFailure projects a failed operation's receipt while leaving its HTTP error intact.
func (r *packageReceipt[T]) decodeFailure(response *resty.Response) {
	if r.value == nil {
		r.value = new(T)
		_ = json.Unmarshal(response.Bytes(), r.value)
	}
}

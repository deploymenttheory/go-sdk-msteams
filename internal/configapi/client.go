// Package configapi adds the evidenced forest-routing header to generated ConfigAPI calls.
package configapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// ErrDiscovery means the service did not return a usable routing endpoint.
var ErrDiscovery = errors.New("configapi discovery response is invalid")

// Client caches discovery only for its injected, already identity-bound client.
// The discovered forest is a header value, never a credential-bearing destination.
type Client struct {
	base   client.Client
	gate   chan struct{}
	mu     sync.RWMutex
	target string
}

// New performs no I/O. The collection owns one instance per session.
func New(base client.Client) *Client {
	if bound, ok := base.(interface{ Underlying() client.Client }); ok {
		base = bound.Underlying()
	}
	if existing, ok := base.(*Client); ok && existing != nil {
		return existing
	}
	if scope, ok := base.(*client.Scope); ok {
		base = scope.Bind(client.TeamsAdmin)
	}
	return &Client{base: base, gate: make(chan struct{}, 1)}
}

// Base returns the injected client, for calls the module sends without forest
// discovery or X-MS-Target-Uri.
func (c *Client) Base() client.Client {
	if c == nil {
		return nil
	}
	return c.base
}

// Do discovers on first use and delegates all requests, errors and replay policy.
func (c *Client) execute(ctx context.Context, request client.Request, result any) (*resty.Response, error) {
	return c.executeTarget(ctx, "", request, result)
}

// NewTargetRequest routes requests to a named service within the discovered forest.
func (c *Client) NewTargetRequest(ctx context.Context, segment string) *client.RequestBuilder {
	return client.NewRequest(ctx, func(ctx context.Context, request client.Request, result any) (*resty.Response, error) {
		return c.executeTarget(ctx, segment, request, result)
	})
}

func (c *Client) executeTarget(ctx context.Context, segment string, request client.Request, result any) (*resty.Response, error) {
	if err := client.CheckContext(ctx); err != nil {
		return nil, err
	}
	if c == nil || c.base == nil {
		return nil, client.ErrClosed
	}
	if strings.ContainsAny(segment, "/\\?#%") || strings.ContainsFunc(segment, func(r rune) bool { return r <= ' ' || r == 0x7f }) || segment == "." || segment == ".." {
		return nil, client.ErrRequest
	}
	target, metadata, err := c.discover(ctx)
	if err != nil {
		return metadata, err
	}
	request.Header = request.Header.Clone()
	if request.Header == nil {
		request.Header = make(http.Header)
	}
	target += segment
	request.Header.Set("X-MS-Target-Uri", target)
	return (c.base).NewRequest(ctx).SetPathSegments((request).Path...).SetQueryValues((request).Query).SetHeaders((request).Header).SetBody((request).Body).SetResult(result).Execute((request).Method, (request).URL)
}

func (c *Client) discover(ctx context.Context) (string, *resty.Response, error) {
	c.mu.RLock()
	target := c.target
	c.mu.RUnlock()
	if target != "" {
		return target, nil, nil
	}
	select {
	case c.gate <- struct{}{}:
	case <-ctx.Done():
		return "", nil, ctx.Err()
	}
	defer func() { <-c.gate }()
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	c.mu.RLock()
	target = c.target
	c.mu.RUnlock()
	if target != "" {
		return target, nil, nil
	}
	var response struct {
		Endpoints struct{ AdminServiceEndpoint string }
	}
	metadata, err := (c.base).NewRequest(ctx).SetPathSegments([]string{"Teams.Tenant", "serviceDiscovery"}...).SetHeaders(http.Header{"Accept": {"application/json"}}).SetResult(&response).Get("")
	if err != nil {
		return "", metadata, err
	}
	if metadata == nil || metadata.StatusCode() != http.StatusOK {
		return "", metadata, ErrDiscovery
	}
	endpoint := response.Endpoints.AdminServiceEndpoint
	if endpoint == "" || strings.Contains(endpoint, "://") {
		return "", metadata, ErrDiscovery
	}
	parsed, err := url.Parse("https://" + endpoint)
	if err != nil || parsed.User != nil || parsed.Hostname() == "" {
		return "", metadata, ErrDiscovery
	}
	// Match the pinned root normalization: drop port, path, query and fragment.
	host := parsed.Hostname()
	if strings.ContainsAny(host, "\r\n\t :/\\") {
		return "", metadata, ErrDiscovery
	}
	target = (&url.URL{Scheme: "https", Host: host, Path: "/"}).String()
	c.mu.Lock()
	c.target = target
	c.mu.Unlock()
	return target, metadata, nil
}

func (c *Client) NewRequest(ctx context.Context) *client.RequestBuilder {
	return client.NewRequest(ctx, c.execute)
}

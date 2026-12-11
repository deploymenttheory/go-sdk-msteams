package policyassignments

import (
	"context"
	"net/url"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

// assignmentClient preserves the generated assignment protocol's
// Uri.EscapeDataString escaping independently of resource request construction.
type assignmentClient struct {
	scope     *client.Scope
	generated *configapi.Client
}

func (c *assignmentClient) NewRequest(ctx context.Context) *client.RequestBuilder {
	return client.NewRequest(ctx, func(ctx context.Context, request client.Request, result any) (*resty.Response, error) {
		if err := client.CheckContext(ctx); err != nil {
			return nil, err
		}
		if c == nil {
			return nil, client.ErrClosed
		}
		environment, err := c.scope.Environment()
		if err != nil {
			return nil, err
		}
		parts := make([]string, len(request.Path))
		for i, value := range request.Path {
			parts[i] = strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
		}
		destination := environment.Endpoints.TeamsAdmin + "/" + strings.Join(parts, "/")
		if query := request.Query.Encode(); query != "" {
			destination += "?" + strings.ReplaceAll(query, "+", "%20")
		}
		return c.generated.NewRequest(ctx).SetHeaders(request.Header).SetBody(request.Body).SetResult(result).Execute(request.Method, destination)
	})
}

package teamtemplate

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// templateClient owns the template backend's additional error envelope.
type templateClient struct{ base client.Client }

func (c *templateClient) NewRequest(ctx context.Context) *client.RequestBuilder {
	return client.NewRequest(ctx, func(ctx context.Context, request client.Request, result any) (*resty.Response, error) {
		response, err := c.base.NewRequest(ctx).SetPathSegments(request.Path...).SetQueryValues(request.Query).SetHeaders(request.Header).SetBody(request.Body).SetResult(result).Execute(request.Method, request.URL)
		var apiError *client.APIError
		if response != nil && errors.As(err, &apiError) && apiError != nil {
			templateError := &Error{APIError: apiError}
			var envelope ErrorEnvelope
			if json.Unmarshal(response.Bytes(), &envelope) == nil {
				templateError.Envelope = &envelope
			}
			return response, templateError
		}
		return response, err
	})
}

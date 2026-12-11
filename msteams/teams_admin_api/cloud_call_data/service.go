// Package cloudcalldata reads and creates the tenant's cloud call data
// connection models, which let on-premises Skype for Business Server deployments
// upload call data to the cloud. Modern responses are arrays; returned records
// are not presumed newly created or owned. The module has no remove cmdlet.
package cloudcalldata

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

const getCommand = "Get-CsCloudCallDataConnectionModern_Get"
const newCommand = "New-CsCloudCallDataConnectionModern_New"

// Service composes the bound ConfigAPI backend with lazy forest discovery.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. Pass the backend bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func request(method, command string) client.Request {

	return client.Request{Method: method, Path: []string{"Teams.InternalSupport", "CloudCallDataConnection"},
		Header: configapi.CommandHeaders(command)}
}

func (s *Service) call(ctx context.Context, req client.Request) ([]*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var decodedResponse6 requestDecodedDecodeConnections
	response, err := s.client.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&decodedResponse6).Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}

	values := decodedResponse6.Value
	return values, response, err
}

// decodeConnections follows the pinned Modern callbacks: empty text is a null
// array, an array can contain null/nonobject models, and object/null roots fail.
func decodeConnections(raw []byte) ([]*Connection, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, nil
	}
	if raw[0] != '[' {
		return nil, client.ErrDecode
	}
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil || items == nil {
		return nil, client.ErrDecode
	}
	values := make([]*Connection, 0, len(items))
	for _, item := range items {
		item = bytes.TrimSpace(item)
		if len(item) == 0 || item[0] != '{' {
			values = append(values, nil)
			continue
		}
		var value Connection
		if json.Unmarshal(item, &value) != nil {
			return nil, client.ErrDecode
		}
		values = append(values, &value)
	}
	return values, nil
}

// List reads all returned connections using the Modern Get route. It preserves
// source cardinality and null entries without selecting an arbitrary item.
func (s *Service) List(ctx context.Context) ([]*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req := request(http.MethodGet, getCommand)

	return s.call(ctx, req)
}

// Create submits one POST and returns every connection in the server response.
// Returned connections are not presumed newly created or owned.
func (s *Service) Create(ctx context.Context) ([]*Connection, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.call(ctx, request(http.MethodPost, newCommand))
}

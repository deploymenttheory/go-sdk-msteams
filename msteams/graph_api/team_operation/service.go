package teamoperation

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

var (
	ErrUnexpectedStatus = client.ErrUnexpectedStatus
)

const minimumPollInterval = 31 * time.Second

// Service owns team-operation status reads on the explicit beta route.
type Service struct{ scope *client.Scope }

// NewService constructs a local dependency without tokens, HTTP or discovery.
func NewService(scope *client.Scope) *Service {
	scope = scope.Bind(client.Graph)

	return &Service{scope: scope}
}

func request(teamID, operationID string) (client.Request, error) {
	if !identifier.UUID(teamID) || strings.TrimSpace(operationID) == "" || operationID == "." || operationID == ".." || strings.ContainsRune(operationID, '\\') || strings.ContainsFunc(operationID, unicode.IsControl) {
		return client.Request{}, client.ErrRequest
	}
	return client.Request{Method: http.MethodGet, Path: []string{"beta", "teams", teamID, "operations", operationID}, Header: http.Header{"Accept": {"application/json"}}}, nil
}

// GetById performs one status-resource read with bounded shared read retries.
// Retries observe the Graph polling minimum. Operation IDs remain opaque single
// segments; target URLs and response headers never redirect this request.
func (s *Service) GetById(ctx context.Context, teamID, operationID string) (*Operation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	req, err := request(teamID, operationID)
	if err != nil {
		return nil, nil, err
	}

	var value Operation
	response, err := s.scope.NewRequest(ctx).
		SetPathSegments(req.
			Path...).SetQueryValues(req.
		Query).SetHeaders(req.
		Header).
		SetBody(req.
			Body).SetResult(&value).
		Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}

	if value.ID != operationID {
		return nil, response, client.ErrOperationState
	}
	return &value, response, nil
}

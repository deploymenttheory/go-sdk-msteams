package teamoperation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/go-resty/resty/v2"
)

var (
	ErrUnexpectedStatus = errors.New("team operation returned an unexpected successful HTTP status")
	directoryID         = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

const minimumPollInterval = 31 * time.Second

// Service owns team-operation status reads on the explicit beta route.
type Service struct{ scope *client.Scope }

// NewService constructs a local dependency without tokens, HTTP or discovery.
func NewService(scope *client.Scope) *Service { return &Service{scope: scope} }

func (s *Service) local() error {
	if s == nil || s.scope == nil || s.scope.Session() == nil {
		return client.ErrClosed
	}
	if s.scope.Backend() != client.Graph {
		return client.ErrDestination
	}
	_, err := s.scope.Session().Info()
	return err
}

func (s *Service) ready(ctx context.Context) error {
	if ctx == nil {
		return client.ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.local()
}

func request(teamID, operationID string) (client.Request, error) {
	if !directoryID.MatchString(teamID) || strings.TrimSpace(operationID) == "" || operationID == "." || operationID == ".." || strings.ContainsRune(operationID, '\\') || strings.ContainsFunc(operationID, unicode.IsControl) {
		return client.Request{}, client.ErrRequest
	}
	return client.Request{Method: http.MethodGet, Path: []string{"beta", "teams", teamID, "operations", operationID}, Header: http.Header{"Accept": {"application/json"}}, Replay: client.ReplaySafe, MinimumRetryDelay: minimumPollInterval}, nil
}

// GetById performs one status-resource read with bounded shared read retries.
// Retries observe the Graph polling minimum. Operation IDs remain opaque single
// segments; target URLs and response headers never redirect this request.
func (s *Service) GetById(ctx context.Context, teamID, operationID string) (*Operation, *resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, nil, err
	}
	req, err := request(teamID, operationID)
	if err != nil {
		return nil, nil, err
	}
	response, err := s.scope.Do(ctx, req, nil)
	if err != nil {
		return nil, response, err
	}
	if response.StatusCode() != http.StatusOK {
		return nil, response, ErrUnexpectedStatus
	}
	var value Operation
	if json.Unmarshal(response.Body(), &value) != nil {
		return nil, response, client.ErrDecode
	}
	if value.ID != operationID {
		return nil, response, client.ErrOperationState
	}
	return &value, response, nil
}

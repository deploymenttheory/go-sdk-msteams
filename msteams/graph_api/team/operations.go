package team

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	teamoperation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_operation"
	"resty.dev/v3"
)

// Graph requires more than 30 seconds between teams-operation status checks.
const operationInterval = 31 * time.Second

var (
	operationPath      = regexp.MustCompile(`^/v1\.0/teams/([^/]+)/operations/([a-zA-Z0-9_-]+)$`)
	odataOperationPath = regexp.MustCompile(`^/v1\.0/teams\('([^']+)'\)/operations\('([a-zA-Z0-9_-]+)'\)$`)
)

// OperationReceipt identifies a submitted asynchronous operation. It contains no
// cached status: use GetOperationById to read the server's operation resource.
type OperationReceipt struct {
	TeamID      string `json:"team_id"`
	OperationID string `json:"operation_id"`
	Location    string `json:"location"`
}

type memberPayload struct {
	Type  string   `json:"@odata.type"`
	Roles []string `json:"roles"`
	User  string   `json:"user@odata.bind"`
}

type createPayload struct {
	Settings
	Template         string          `json:"template@odata.bind"`
	DisplayName      string          `json:"displayName"`
	Description      *string         `json:"description,omitempty"`
	Visibility       *Visibility     `json:"visibility,omitempty"`
	FirstChannelName *string         `json:"firstChannelName,omitempty"`
	Members          []memberPayload `json:"members,omitempty"`
}

// Create submits a native team create exactly once. An application request must
// specify an initial user. It does not resolve users, create a group first, wait,
// or automatically delete anything after an ambiguous response.
func (s *Service) Create(ctx context.Context, value CreateRequest) (*OperationReceipt, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if strings.TrimSpace(value.DisplayName) == "" {
		return nil, nil, client.ErrRequest
	}
	if value.TemplateID == "" {
		value.TemplateID = "standard"
	}
	if !bindingID.MatchString(value.TemplateID) {
		return nil, nil, client.ErrRequest
	}
	mode, err := s.mode()
	if err != nil {
		return nil, nil, err
	}
	if mode == auth.Application && len(value.Members) == 0 {
		return nil, nil, client.ErrRequest
	}
	env, err := s.scope.Environment()
	if err != nil {
		return nil, nil, err
	}
	origin := env.Endpoints.Graph
	body := createPayload{Settings: value.Settings,
		Template:    origin + "/v1.0/teamsTemplates('" + value.TemplateID + "')",
		DisplayName: value.DisplayName, Description: value.Description,
		Visibility: value.Visibility, FirstChannelName: value.FirstChannelName}
	for _, member := range value.Members {
		if !identifier.UUID(member.UserID) {
			return nil, nil, client.ErrRequest
		}
		roles := []string{}
		if member.Owner {
			roles = []string{"owner"}
		}
		body.Members = append(body.Members, memberPayload{Type: "#microsoft.graph.aadUserConversationMember",
			Roles: roles, User: origin + "/v1.0/users('" + member.UserID + "')"})
	}
	req := request(http.MethodPost, "teams")
	req.Body = body
	return s.submit(ctx, req, "")
}

// Archive submits the archive operation. Omitting the option sends no body;
// this intentionally follows Graph rather than PowerShell's JSON-null artifact.
func (s *Service) Archive(ctx context.Context, id string, options ArchiveOptions) (*OperationReceipt, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.UUID(id) {
		return nil, nil, client.ErrRequest
	}
	if options.ShouldSetSpoSiteReadOnlyForMembers != nil {
		mode, err := s.mode()
		if err != nil {
			return nil, nil, err
		}
		if mode == auth.Application {
			return nil, nil, ErrArchiveOption
		}
	}
	req := request(http.MethodPost, "teams", id, "archive")
	if options.ShouldSetSpoSiteReadOnlyForMembers != nil {
		req.Body = options
	}
	return s.submit(ctx, req, id)
}

// Unarchive sends no body, as documented by Graph. It does not send the pinned
// PowerShell helper's empty JSON string or pre-read the archive state.
func (s *Service) Unarchive(ctx context.Context, id string) (*OperationReceipt, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.UUID(id) {
		return nil, nil, client.ErrRequest
	}
	return s.submit(ctx, request(http.MethodPost, "teams", id, "unarchive"), id)
}

func (s *Service) submit(ctx context.Context, req client.Request, expectedTeam string) (*OperationReceipt, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}
	teamID, operationID, location, err := s.operationLocation(response.Header().Get("Location"))
	if err != nil {
		return nil, response, err
	}
	if expectedTeam != "" && !strings.EqualFold(teamID, expectedTeam) {
		return nil, response, client.ErrOperation
	}
	return &OperationReceipt{TeamID: teamID, OperationID: operationID, Location: location}, response, nil
}

// operationLocation resolves only the documented team-operation route. Graph
// examples omit the version in root-relative OData locations, so that exact
// family is resolved against v1.0 explicitly. Arbitrary same-origin routes,
// network-path references, queries, alternate versions and destinations fail.
func (s *Service) operationLocation(location string) (string, string, string, error) {
	u, err := url.Parse(location)
	if err != nil || location == "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.User != nil || u.Opaque != "" {
		return "", "", "", client.ErrOperation
	}
	if u.Scheme == "" {
		if u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
			return "", "", "", client.ErrOperation
		}
		env, envErr := s.scope.Environment()
		if envErr != nil {
			return "", "", "", envErr
		}
		origin, _ := url.Parse(env.Endpoints.Graph) // Validated by session construction.
		u.Scheme, u.Host = origin.Scheme, origin.Host
		if strings.HasPrefix(u.Path, "/teams('") {
			u.Path, u.RawPath = "/v1.0"+u.Path, ""
		}
	}
	if err := s.scope.ValidateRequest(client.Request{Method: http.MethodGet, URL: u.String()}); err != nil {
		return "", "", "", err
	}
	parts := operationPath.FindStringSubmatch(u.Path)
	if parts == nil {
		parts = odataOperationPath.FindStringSubmatch(u.Path)
	}
	if len(parts) != 3 || !identifier.UUID(parts[1]) {
		return "", "", "", client.ErrOperation
	}
	return parts[1], parts[2], u.String(), nil
}

// GetOperationById reads the actual v1.0 operation resource once. It does not
// interpret server status or poll for completion. Callers schedule further reads.
func (s *Service) GetOperationById(ctx context.Context, teamID, operationID string) (*teamoperation.Operation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.UUID(teamID) || strings.TrimSpace(operationID) == "" || operationID == "." || operationID == ".." || strings.ContainsRune(operationID, '\\') || strings.ContainsFunc(operationID, unicode.IsControl) {
		return nil, nil, client.ErrRequest
	}
	req := request(http.MethodGet, "teams", teamID, "operations", operationID)

	var value teamoperation.Operation
	response, err := s.scope.NewRequest(ctx).
		SetPathSegments(req.Path...,
		).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.
		Body,
	).SetResult(&value).
		Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}

	if value.ID != operationID {
		return nil, response, client.ErrOperationState
	}
	return &value, response, nil
}

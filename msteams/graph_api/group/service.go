package group

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"resty.dev/v3"
)

var (
	ErrUnexpectedStatus = client.ErrUnexpectedStatus
	extensionName       = regexp.MustCompile(`^extension_[0-9a-fA-F]{32}_[A-Za-z0-9_]+$`)
)

// Service manages backing-group lifecycle independently of teamification.
// It owns no credentials or worker; all requests use the client's Graph scope.
type Service struct{ scope *client.Scope }

// NewService constructs a lazy resource without authentication or HTTP.
func NewService(scope *client.Scope) *Service {
	scope = scope.Bind(client.Graph)

	return &Service{scope: scope}
}

func request(method string, path ...string) client.Request {
	req := client.Request{Method: method, Path: append([]string{"v1.0", "groups"}, path...), Header: http.Header{"Accept": {"application/json"}}}
	return req
}

func (s *Service) resource(ctx context.Context, req client.Request, status int) (*Group, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var value Group
	response, err := s.scope.NewRequest(ctx).
		SetPathSegments(req.Path...).
		SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).SetResult(&value).
		Execute(req.Method, req.URL)
	if err != nil {
		return nil, response, err
	}

	return &value, response, nil
}

type createPayload struct {
	Properties
	GroupTypes              []string  `json:"groupTypes"`
	MailEnabled             bool      `json:"mailEnabled"`
	SecurityEnabled         bool      `json:"securityEnabled"`
	Owners                  *[]string `json:"owners@odata.bind,omitempty"`
	Members                 *[]string `json:"members@odata.bind,omitempty"`
	CreationOptions         *[]string `json:"creationOptions,omitempty"`
	ResourceBehaviorOptions *[]string `json:"resourceBehaviorOptions,omitempty"`
}

func (s *Service) createBody(value CreateRequest) (map[string]json.RawMessage, error) {
	if value.DisplayName == nil || strings.TrimSpace(*value.DisplayName) == "" || value.MailNickname == nil || strings.TrimSpace(*value.MailNickname) == "" {
		return nil, client.ErrRequest
	}
	if len(value.OwnerIDs)+len(value.MemberIDs) > 20 {
		return nil, client.ErrRequest
	}
	for _, ids := range [][]string{value.OwnerIDs, value.MemberIDs} {
		for _, id := range ids {
			if !identifier.UUID(id) {
				return nil, client.ErrRequest
			}
		}
	}
	for name, raw := range value.Extensions {
		if !extensionName.MatchString(name) || !json.Valid(raw) {
			return nil, client.ErrRequest
		}
	}
	env, err := s.scope.Environment()
	if err != nil {
		return nil, err
	}
	bind := func(ids []string) *[]string {
		if ids == nil {
			return nil
		}
		result := make([]string, 0, len(ids))
		for _, id := range ids {
			result = append(result, env.Endpoints.Graph+"/v1.0/users/"+id)
		}
		return &result
	}
	body := createPayload{Properties: value.Properties, GroupTypes: value.GroupTypes, MailEnabled: value.MailEnabled, SecurityEnabled: value.SecurityEnabled,
		Owners: bind(value.OwnerIDs), Members: bind(value.MemberIDs), CreationOptions: value.CreationOptions, ResourceBehaviorOptions: value.ResourceBehaviorOptions}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, client.ErrRequest
	}
	var payload map[string]json.RawMessage
	if json.Unmarshal(encoded, &payload) != nil {
		return nil, client.ErrRequest
	}
	for name, raw := range value.Extensions {
		payload[name] = raw
	}
	return payload, nil
}

// Create submits one group create and returns the 201 snapshot. It does not
// resolve owners, choose visibility/provisioning flags, create a team, wait or
// compensate. Owners/members are user directory IDs; at most 20 relationships
// can be included. Graph enforces type/field/consent restrictions. App-only
// ownerless creation has special provisioning/manageability limitations.
func (s *Service) Create(ctx context.Context, value CreateRequest) (*Group, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := s.createBody(value)
	if err != nil {
		return nil, nil, err
	}
	req := request(http.MethodPost)
	req.Body = body
	result, receipt, err := s.resource(ctx, req, http.StatusCreated)
	if !slices.Contains(value.GroupTypes, "Unified") {
		if wire.EmptyCreate(receipt, err) {
			return nil, receipt, client.ErrDecode
		}
		return result, receipt, err
	}
	return wire.ReadCreatedFromList(ctx, result, receipt, err,
		func(ctx context.Context) ([]Group, error) {
			filter := "mailNickname eq '" + strings.ReplaceAll(*value.MailNickname, "'", "''") + "'"
			list, err := s.ListAll(ctx, ListOptions{Filter: filter}, client.PagingOptions{})
			return list.Items, err
		},
		func(group Group) string {
			if group.MailNickname == nil || !strings.EqualFold(*group.MailNickname, *value.MailNickname) ||
				!slices.Contains(group.GroupTypes, "Unified") {
				return ""
			}
			return group.ID
		},
		func(ctx context.Context, id string) (*Group, *resty.Response, error) {
			return s.GetById(ctx, id, ReadOptions{})
		},
	)
}

// ReadOptions selects group fields, including extension fields not in defaults.
type ReadOptions struct{ Select []string }

// GetById reads a native group, without hydrating its team or relationships.
func (s *Service) GetById(ctx context.Context, id string, options ReadOptions) (*Group, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !identifier.UUID(id) {
		return nil, nil, client.ErrRequest
	}
	req := request(http.MethodGet, id)
	query, err := selectQuery(options.Select)
	if err != nil {
		return nil, nil, err
	}
	req.Query = query
	return s.resource(ctx, req, http.StatusOK)
}

// UpdateById patches the five writable backing-group properties used by the
// pinned team command. Nil fields stay omitted; explicit empty strings survive.
// Team settings are a separate request with an independent outcome.
func (s *Service) UpdateById(ctx context.Context, id string, value UpdateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.UUID(id) {
		return nil, client.ErrRequest
	}
	req := request(http.MethodPatch, id)
	req.Body = value
	return s.empty(ctx, req)
}

// DeleteById deletes the group and associated resources, including a backing
// team when present. It never infers ownership or attempts automatic recovery.
func (s *Service) DeleteById(ctx context.Context, id string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !identifier.UUID(id) {
		return nil, client.ErrRequest
	}
	return s.empty(ctx, request(http.MethodDelete, id))
}

func (s *Service) empty(ctx context.Context, req client.Request) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	response, err := s.scope.NewRequest(ctx).SetPathSegments(req.Path...).SetQueryValues(req.Query).SetHeaders(req.Header).SetBody(req.Body).Execute(req.Method, req.URL)

	return response, err
}

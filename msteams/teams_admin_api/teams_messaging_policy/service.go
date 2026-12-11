package teamsmessagingpolicy

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

const resourceName = "TeamsMessagingPolicy"
const getCommand = "Get-CsTeamsMessagingPolicy"
const newCommand = "New-CsTeamsMessagingPolicy"
const setCommand = "Set-CsTeamsMessagingPolicy"
const deleteCommand = "Remove-CsTeamsMessagingPolicy"
const grantCommand = "Grant-CsTeamsMessagingPolicy"

// Service uses the compiled policy provider with an injected Teams scope.
type Service struct {
	resource *policyrp.Resource[Policy]
	grants   client.ServiceClient
}

// NewService constructs the resource without authentication, discovery or HTTP.
// backend is the collection's shared generated ConfigAPI transport.
func NewService(scope *client.Scope, backend client.Client) *Service {
	backend = client.Ensure(backend)

	return &Service{resource: policyrp.New(scope, resourceName, func(p *Policy) *string { return p.Identity }), grants: client.NewServiceClient(configapi.New(backend))}
}

// GetById reads one compiled policy with an explicit full identity.
func (s *Service) GetById(ctx context.Context, id string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(id) {
		return nil, nil, ErrInput
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get(id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// List reads a bare collection and places exact Global identities first.
func (s *Service) List(ctx context.Context) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// ListFiltered applies compiled Identity/Tag wildcards; whitespace stays literal.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, getCommand)
}

// Create submits one compiled POST without an implicit Global read.
func (s *Service) Create(ctx context.Context, id string, input CreateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if e := validateSettings(input.Settings); e != nil {
		return nil, nil, e
	}
	body, e := policyrp.Fields(input.Settings)
	if e != nil {
		return nil, nil, e
	}
	if e := policyrp.Identity(body, id, policy.Field[string]{}, input.Controls); e != nil {
		return nil, nil, e
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", newCommand).SetBody(body).SetResult(&result).Execute(http.MethodPost, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// UpdateById sends one sparse compiled PATCH and returns its response body.
// Omitted settings are unchanged. Force alone is not a setting.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if e := validateSettings(input.Settings); e != nil {
		return nil, nil, e
	}
	body, e := policyrp.Fields(input.Settings)
	if e != nil {
		return nil, nil, e
	}
	if len(body) == 0 {
		return nil, nil, ErrInput
	}
	if e := policyrp.Identity(body, id, policy.Field[string]{}, input.Controls); e != nil {
		return nil, nil, e
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", setCommand).SetBody(body).SetResult(&result).Execute(http.MethodPatch, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// DeleteById sends the compiled Identity/optional Force JSON body once.
func (s *Service) DeleteById(ctx context.Context, id string, controls policy.Controls) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, e := policyrp.Fields(struct{}{})
	if e != nil {
		return nil, nil, e
	}
	if e := policyrp.Identity(body, id, policy.Field[string]{}, controls); e != nil {
		return nil, nil, e
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", deleteCommand).SetBody(body).SetResult(&result).Execute(http.MethodDelete, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

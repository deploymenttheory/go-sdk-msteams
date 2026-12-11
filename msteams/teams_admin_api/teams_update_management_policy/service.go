package teamsupdatemanagementpolicy

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

// Service binds TeamsUpdateManagementPolicy operations to the direct compiled protocol.
type Service struct {
	resource *policyrp.Resource[Policy]
	modern   client.ServiceClient
}

// NewService constructs a service without discovery, credentials or network I/O.
// backend is the collection's shared generated ConfigAPI transport.
func NewService(scope *client.Scope, backend client.Client) *Service {
	backend = client.Ensure(backend)

	return &Service{modern: client.NewServiceClient(configapi.New(backend)), resource: policyrp.New(scope, "TeamsUpdateManagementPolicy", func(v *Policy) *string { return v.Identity })}
}

// GetById reads the supplied identity, including an explicitly selected Global.
func (s *Service) GetById(ctx context.Context, id string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(id) {
		return nil, nil, ErrInput
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsTeamsUpdateManagementPolicy").SetResult(&result).Get(id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// List returns the bare collection with exact Global identities first.
func (s *Service) List(ctx context.Context) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsTeamsUpdateManagementPolicy").SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// ListFiltered applies the pinned local Identity/Tag wildcard selection.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, "Get-CsTeamsUpdateManagementPolicy")
}

// UpdateById sends only bound settings, without an implicit preparation read.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if e := validateSettings(input.ScalarSettings); e != nil {
		return nil, nil, e
	}
	fields, err := policyrp.Fields(input.Settings)
	if err != nil {
		return nil, nil, err
	}
	if len(fields) == 0 {
		return nil, nil, ErrInput
	}
	if err := policyrp.Identity(fields, id, policy.Field[string]{}, input.Controls); err != nil {
		return nil, nil, err
	}
	var result *Policy
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Set-CsTeamsUpdateManagementPolicy").SetBody(fields).SetResult(&result).Execute(http.MethodPatch, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// Create submits one sparse POST using the supplied settings.
func (s *Service) Create(ctx context.Context, id string, input CreateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if e := validateSettings(input.ScalarSettings); e != nil {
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
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "New-CsTeamsUpdateManagementPolicy").SetBody(body).SetResult(&result).Execute(http.MethodPost, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// DeleteById sends the compiled Identity and optional Force body once.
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
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Remove-CsTeamsUpdateManagementPolicy").SetBody(body).SetResult(&result).Execute(http.MethodDelete, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

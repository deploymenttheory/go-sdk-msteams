package teamsmultitenantorganizationconfiguration

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

// Service binds multi-tenant organization configuration operations to the direct compiled protocol.
type Service struct {
	resource *policyrp.Resource[Configuration]
}

// NewService constructs a service without discovery, credentials or network I/O.
func NewService(scope *client.Scope) *Service {
	return &Service{resource: policyrp.New(scope, "TeamsMultiTenantOrganizationConfiguration", func(v *Configuration) *string { return v.Identity })}
}

// GetById reads the supplied identity, including an explicitly selected Global.
func (s *Service) GetById(ctx context.Context, id string) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(id) {
		return nil, nil, ErrInput
	}
	var result *Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsTeamsMultiTenantOrganizationConfiguration").SetResult(&result).Get(id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// List returns the bare collection with exact Global identities first.
func (s *Service) List(ctx context.Context) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Get-CsTeamsMultiTenantOrganizationConfiguration").SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// ListFiltered applies the pinned local Identity/Tag wildcard selection.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, "Get-CsTeamsMultiTenantOrganizationConfiguration")
}

// UpdateById sends only bound settings, without an implicit preparation read.
func (s *Service) UpdateById(ctx context.Context, id string, input UpdateRequest) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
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
	var result *Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", "Set-CsTeamsMultiTenantOrganizationConfiguration").SetBody(fields).SetResult(&result).Execute(http.MethodPatch, id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

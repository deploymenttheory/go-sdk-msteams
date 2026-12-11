package teamsmeetingtemplateconfiguration

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"resty.dev/v3"
)

const resourceName = "TeamsMeetingTemplateConfiguration"
const getCommand = "Get-CsTeamsMeetingTemplateConfiguration"

// Service uses the compiled policy provider with an injected Teams scope.
type Service struct {
	resource *policyrp.Resource[Configuration]
}

// NewService constructs the resource without authentication, discovery or HTTP.
func NewService(scope *client.Scope) *Service {
	return &Service{resource: policyrp.New(scope, resourceName, func(p *Configuration) *string { return p.Identity })}
}

// GetById reads one compiled policy with an explicit full identity.
func (s *Service) GetById(ctx context.Context, id string) (*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(id) {
		return nil, nil, ErrInput
	}
	var result *Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get(id)
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// List reads a bare collection and places exact Global identities first.
func (s *Service) List(ctx context.Context) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var result []*Configuration
	response, err := s.resource.NewRequest(ctx).SetHeader("X-MS-CmdletName", getCommand).SetResult(&result).Get("")
	if err != nil {
		return nil, response, err
	}
	return result, response, nil
}

// ListFiltered applies compiled Identity/Tag wildcards; whitespace stays literal.
func (s *Service) ListFiltered(ctx context.Context, pattern string) ([]*Configuration, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.resource.ListFiltered(ctx, pattern, getCommand)
}

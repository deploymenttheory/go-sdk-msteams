package teamsmeetingtemplatepermissionpolicy

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

// Assign requires one explicit scope. The parameterless Grant/Identity set has
// no matching source operation; missing/mixed selection rejects before HTTP.
// Nil/empty PolicyName remain distinct; backend clear/effect semantics are separate.
func (s *Service) Assign(ctx context.Context, input policy.Assignment) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.resource.Assign(ctx, grantCommand, input)
}
func (s *Service) AssignUser(ctx context.Context, id string, name *string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.Assign(ctx, policy.Assignment{User: &policy.UserAssignment{Identity: id, PolicyName: name}})
}
func (s *Service) AssignGroup(ctx context.Context, id string, name *string, rank int32) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.Assign(ctx, policy.Assignment{Group: &policy.GroupAssignment{ID: id, PolicyName: name, Rank: rank}})
}
func (s *Service) AssignTenantDefault(ctx context.Context, name *string, force bool) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.Assign(ctx, policy.Assignment{Tenant: &policy.TenantAssignment{PolicyName: name, Force: force}})
}

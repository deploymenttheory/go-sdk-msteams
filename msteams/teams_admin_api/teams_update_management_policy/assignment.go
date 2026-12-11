package teamsupdatemanagementpolicy

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policygrant"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"resty.dev/v3"
)

// AssignToUser requires a policy name argument; empty sends the captured clear form.
func (s *Service) AssignToUser(ctx context.Context, user, policyName string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return policygrant.New(s.modern, resourceName, grantCommand, ErrInput, client.ErrDecode).User(ctx, user, policyName)
}

// AssignTenantDefault submits the native tenant grant. The source mapped helper
// can send forceSwitchPresent; the public family wrapper does not expose Force.
func (s *Service) AssignTenantDefault(ctx context.Context, policyName string, force bool) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return policygrant.New(s.modern, resourceName, grantCommand, ErrInput, client.ErrDecode).Tenant(ctx, policyName, force)
}

// AssignToGroup returns the native operation receipt on 202 and nil on 204.
// A nonnil priority explicitly sends zero; Assign applies source Rank-zero omission.
func (s *Service) AssignToGroup(ctx context.Context, group, policyName string, priority *int32) (*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	value, response, err := policygrant.New(s.modern, resourceName, grantCommand, ErrInput, client.ErrDecode).Group(ctx, group, policyName, priority)
	return (*GroupAssignment)(value), response, err
}

// Assign selects one source scope. It omits zero group Rank like the wrapper.
func (s *Service) Assign(ctx context.Context, input Assignment) (*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	value, response, err := policygrant.New(s.modern, resourceName, grantCommand, ErrInput, client.ErrDecode).Assign(ctx, policygrant.Assignment{
		User:   (*policygrant.UserAssignment)(input.User),
		Tenant: (*policygrant.TenantAssignment)(input.Tenant),
		Group:  (*policygrant.GroupGrant)(input.Group),
	})
	return (*GroupAssignment)(value), response, err
}

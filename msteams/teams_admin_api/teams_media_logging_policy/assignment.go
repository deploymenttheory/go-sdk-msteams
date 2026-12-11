package teamsmedialoggingpolicy

import (
	"context"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policygrant"

	"resty.dev/v3"
)

// AssignToUser maps the Grant Identity parameter set. The policy name is a
// required argument: the modern helper rejects an unbound PolicyName, and an
// empty name sends the clear form that removes the direct user assignment.
func (s *Service) AssignToUser(ctx context.Context, user, policyName string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return policygrant.New(s.client, resourceName, grantCommand, ErrInput, ErrResponse).User(ctx, user, policyName)
}

// AssignTenantDefault maps the GrantToTenant parameter set. The public wrapper
// does not expose Force; the underlying helper's forceSwitchPresent is
// available here, while Assign always sends false.
func (s *Service) AssignTenantDefault(ctx context.Context, policyName string, force bool) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return policygrant.New(s.client, resourceName, grantCommand, ErrInput, ErrResponse).Tenant(ctx, policyName, force)
}

// AssignToGroup maps the GrantToGroup parameter set. It retains 202 acceptance
// separately from 204, without polling. A nonnil priority explicitly sends
// zero; Assign applies the wrapper's Rank-zero omission.
func (s *Service) AssignToGroup(ctx context.Context, group, policyName string, priority *int32) (*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	value, response, err := policygrant.New(s.client, resourceName, grantCommand, ErrInput, ErrResponse).Group(ctx, group, policyName, priority)
	return (*GroupAssignment)(value), response, err
}

// Assign selects exactly one public Grant parameter set. It omits a zero group
// Rank like the wrapper and never sends tenant Force.
func (s *Service) Assign(ctx context.Context, input Assignment) (*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	value, response, err := policygrant.New(s.client, resourceName, grantCommand, ErrInput, ErrResponse).Assign(ctx, policygrant.Assignment{
		User:   (*policygrant.UserAssignment)(input.User),
		Tenant: (*policygrant.TenantAssignment)(input.Tenant),
		Group:  (*policygrant.GroupGrant)(input.Group),
	})
	return (*GroupAssignment)(value), response, err
}

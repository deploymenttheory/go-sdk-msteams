package policyrp

import (
	"context"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/go-resty/resty/v2"
)

// Assign sends the compiled provider's single selected grant. Nil policy names,
// bound rank zero and tenant field casing are part of this protocol.
func (s *Resource[T]) Assign(ctx context.Context, command string, input policy.Assignment) (*T, *resty.Response, error) {
	if err := s.Ready(ctx); err != nil {
		return nil, nil, err
	}
	count := 0
	if input.User != nil {
		count++
	}
	if input.Group != nil {
		count++
	}
	if input.Tenant != nil {
		count++
	}
	if count != 1 {
		return nil, nil, policy.ErrInput
	}
	var method string
	var path []string
	var body map[string]any
	switch {
	case input.User != nil:
		if !ValidIdentity(input.User.Identity) {
			return nil, nil, policy.ErrInput
		}
		method = http.MethodPatch
		path = []string{"Skype.Policy", "users", input.User.Identity, "policies", s.name}
		body = map[string]any{"policyName": input.User.PolicyName, "additionalParameters": nil}
	case input.Group != nil:
		if !ValidIdentity(input.Group.ID) {
			return nil, nil, policy.ErrInput
		}
		method = http.MethodPost
		path = []string{"Skype.Policy", "groupPolicyAssignments", input.Group.ID, "policyTypes", s.name}
		body = map[string]any{"policyName": input.Group.PolicyName, "priority": input.Group.Rank}
	case input.Tenant != nil:
		method = http.MethodPatch
		path = []string{"Skype.Policy", "tenants", "policies", s.name}
		body = map[string]any{"PolicyName": input.Tenant.PolicyName, "additionalParameters": nil, "forceSwitchPresent": input.Tenant.Force}
	}
	r, err := s.Do(ctx, command, method, path, body, client.ReplayNever)
	if err != nil {
		return nil, r, err
	}
	value, err := Decode[T](r)
	return value, r, err
}

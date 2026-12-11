package teamsenhancedencryptionpolicy

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

// AssignToUser requires a policy name argument; empty sends the captured clear form.
func (s *Service) AssignToUser(ctx context.Context, user, policyName string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validIdentity(user) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{"Skype.Policy", "users", user, "policies", resourceName}...).SetHeaders(configapi.CommandHeaders(grantCommand)).SetBody(map[string]any{"policyName": policyName}).SetResult(nil).Patch("")
}

// AssignTenantDefault submits the native tenant grant. The source mapped helper
// can send forceSwitchPresent; the public family wrapper does not expose Force.
func (s *Service) AssignTenantDefault(ctx context.Context, policyName string, force bool) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.client.NewRequest(ctx).SetPathSegments([]string{"Skype.Policy", "tenants", "policies", resourceName}...).SetHeaders(configapi.CommandHeaders(grantCommand)).SetBody(map[string]any{"policyName": policyName, "forceSwitchPresent": force}).SetResult(nil).Patch("")
}

// AssignToGroup returns the native operation receipt on 202 and nil on 204.
// A nonnil priority explicitly sends zero; Assign applies source Rank-zero omission.
func (s *Service) AssignToGroup(ctx context.Context, group, policyName string, priority *int32) (*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validIdentity(group) {
		return nil, nil, ErrInput
	}
	body := map[string]any{"policyName": policyName}
	if priority != nil {
		body["priority"] = *priority
	}
	var raw json.RawMessage
	r, e := s.client.NewRequest(ctx).SetPathSegments([]string{"Skype.Policy", "groupPolicyAssignments", group, "policyTypes", resourceName}...).SetHeaders(configapi.CommandHeaders(grantCommand)).SetBody(body).SetResult((&raw)).Post("")
	if e != nil {
		return nil, r, e
	}
	if r.StatusCode() == http.StatusNoContent {
		return nil, r, nil
	}
	var fields map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, r, client.ErrDecode
	}
	out := &GroupAssignment{}
	if json.Unmarshal(raw, out) != nil {
		return nil, r, client.ErrDecode
	}
	out.RawJSON = append(json.RawMessage(nil), raw...)
	return out, r, nil
}

// Assign selects one source scope. It omits zero group Rank like the wrapper.
func (s *Service) Assign(ctx context.Context, input Assignment) (*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	count := 0
	if input.User != nil {
		count++
	}
	if input.Tenant != nil {
		count++
	}
	if input.Group != nil {
		count++
	}
	if count != 1 {
		return nil, nil, ErrInput
	}
	if v := input.User; v != nil {
		r, e := s.AssignToUser(ctx, v.Identity, v.PolicyName)
		return nil, r, e
	}
	if v := input.Tenant; v != nil {
		r, e := s.AssignTenantDefault(ctx, v.PolicyName, false)
		return nil, r, e
	}
	v := input.Group
	priority := v.Rank
	if priority != nil && *priority == 0 {
		priority = nil
	}
	return s.AssignToGroup(ctx, v.ID, v.PolicyName, priority)
}

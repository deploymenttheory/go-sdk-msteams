package teamsmessagingpolicy

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/go-resty/resty/v2"
)

// AssignToUser requires a policy name argument; empty clears the direct assignment.
func (s *Service) AssignToUser(ctx context.Context, user, policyName string) (*resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, e
	}
	if !policyrp.ValidIdentity(user) {
		return nil, ErrInput
	}
	return s.do(ctx, grantCommand, client.Request{Method: http.MethodPatch, Path: []string{"Skype.Policy", "users", user, "policies", resourceName}, Body: map[string]any{"policyName": policyName}, Replay: client.ReplayNever}, nil, http.StatusOK)
}

// AssignTenantDefault submits the native tenant grant. The source mapped helper
// can send forceSwitchPresent; the public family wrapper does not expose Force.
func (s *Service) AssignTenantDefault(ctx context.Context, policyName string, force bool) (*resty.Response, error) {
	return s.do(ctx, grantCommand, client.Request{Method: http.MethodPatch, Path: []string{"Skype.Policy", "tenants", "policies", resourceName}, Body: map[string]any{"policyName": policyName, "forceSwitchPresent": force}, Replay: client.ReplayNever}, nil, http.StatusOK)
}

// AssignToGroup returns the native operation receipt on 202 and nil on 204.
// A nonnil priority explicitly sends zero; Assign applies source Rank-zero omission.
func (s *Service) AssignToGroup(ctx context.Context, group, policyName string, priority *int32) (*GroupAssignment, *resty.Response, error) {
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
	}
	if !policyrp.ValidIdentity(group) {
		return nil, nil, ErrInput
	}
	body := map[string]any{"policyName": policyName}
	if priority != nil {
		body["priority"] = *priority
	}
	var raw json.RawMessage
	r, e := s.do(ctx, grantCommand, client.Request{Method: http.MethodPost, Path: []string{"Skype.Policy", "groupPolicyAssignments", group, "policyTypes", resourceName}, Body: body, Replay: client.ReplayNever}, &raw, http.StatusAccepted, http.StatusNoContent)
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
	if e := s.ready(ctx); e != nil {
		return nil, nil, e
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

// grant uses generated ConfigAPI discovery; compiled CRUD uses the direct provider.
func (s *Service) do(ctx context.Context, command string, request client.Request, result any, statuses ...int) (*resty.Response, error) {
	if err := s.ready(ctx); err != nil {
		return nil, err
	}
	request.Header = http.Header{"Accept": {"application/json"}, "X-MS-CmdletName": {command}}
	response, err := s.grants.Do(ctx, request, result)
	if err != nil {
		return response, err
	}
	for _, status := range statuses {
		if response != nil && response.StatusCode() == status {
			return response, nil
		}
	}
	return response, client.ErrDecode
}

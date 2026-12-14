package applicationaccesspolicy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"resty.dev/v3"
)

// ErrResponse identifies a success response outside the evidenced operation contract.
var ErrResponse = client.ErrResponse

// Service uses an injected backend client and adds ConfigAPI discovery/routing.
type Service struct{ client client.ServiceClient }

// NewService performs no I/O. The backend must be bound to ConfigAPI's audience.
func NewService(base client.Client) *Service {
	base = client.Ensure(base)
	return &Service{client: client.NewServiceClient(configapi.New(base))}
}

func path(identity string) []string {

	base := []string{"Skype.Policy", "configurations", "ApplicationAccessPolicy"}
	if identity != "" {
		base = append(base, "configuration", identity)
	}
	return base
}

func validIdentity(identity string) bool {
	return strings.TrimSpace(identity) != "" && identity != "." && identity != ".." && !strings.ContainsAny(identity, "\x00\r\n")
}

// GetById reads one policy; Identity is escaped as one complete path segment.
func (s *Service) GetById(ctx context.Context, identity string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validIdentity(identity) {
		return nil, nil, ErrInput
	}
	var policy Policy
	response, err := s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(make(http.Header)).SetResult((&policy)).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "Get-CsApplicationAccessPolicy").Get("")
	if err != nil {
		return nil, response, err
	}
	if policy.RawFields == nil {
		return nil, response, client.ErrDecode
	}
	return &policy, response, nil
}

// List reads the service's bare array. No unlimited paging guarantee is inferred.
func (s *Service) List(ctx context.Context) ([]Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	var raw json.RawMessage
	response, err := s.client.NewRequest(ctx).SetPathSegments(path("")...).SetHeaders(make(http.Header)).SetResult((&raw)).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "Get-CsApplicationAccessPolicy").Get("")
	if err != nil {
		return nil, response, err
	}
	var policies []Policy
	if len(raw) == 0 || json.Unmarshal(raw, &policies) != nil || policies == nil {
		return nil, response, client.ErrDecode
	}
	// Match the mapped Get wrapper's stable, case-insensitive Global-first
	// partition while retaining each received snapshot and raw response.
	slices.SortStableFunc(policies, func(left, right Policy) int {
		a, b := strings.EqualFold(left.Identity, "Global"), strings.EqualFold(right.Identity, "Global")
		if a == b {
			return 0
		}
		if a {
			return -1
		}
		return 1
	})
	return policies, response, nil
}

// Create submits one POST and reads the policy back on an empty success response.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validIdentity(input.Identity) {
		return nil, nil, ErrInput
	}
	body, err := writeBody(input.Identity, input.AppIDs, input.Description)
	if err != nil {
		return nil, nil, err
	}
	var value Policy
	response, err := s.client.NewRequest(ctx).SetPathSegments(path("")...).SetHeaders(make(http.Header)).SetBody(body).SetResult((&value)).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "New-CsApplicationAccessPolicy").Post("")
	if err != nil {
		return nil, response, err
	}
	if value.RawFields == nil {
		return wire.ReadCreated(ctx, nil, response, nil, input.Identity, s.List, func(item Policy) string {
			return item.Identity
		}, s.GetById)
	}
	return &value, response, nil
}

// UpdateById sends the evidenced sparse PUT, not PATCH. Nil fields remain
// absent; empty Description and an explicit empty AppIDs replacement survive.
func (s *Service) UpdateById(ctx context.Context, identity string, input UpdateRequest) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validIdentity(identity) {
		return nil, ErrInput
	}
	body, err := writeBody(identity, input.AppIDs, input.Description)
	if err != nil {
		return nil, err
	}
	return s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(make(http.Header)).SetBody(body).SetResult(nil).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "Set-CsApplicationAccessPolicy").Put("")
}

// DeleteById removes one policy and returns its HTTP metadata.
func (s *Service) DeleteById(ctx context.Context, identity string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validIdentity(identity) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments(path(identity)...).SetHeaders(make(http.Header)).SetResult(nil).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "Remove-CsApplicationAccessPolicy").Delete("")
}

// AssignToUser assigns a policy. Empty policyName sends the evidenced clear form.
func (s *Service) AssignToUser(ctx context.Context, user, policyName string) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	if !validIdentity(user) {
		return nil, ErrInput
	}
	return s.client.NewRequest(ctx).SetPathSegments([]string{"Skype.Policy", "users", user, "policies", "ApplicationAccessPolicy"}...).SetHeaders(make(http.Header)).SetBody(map[string]any{"policyName": policyName}).SetResult(nil).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "Grant-CsApplicationAccessPolicy").Patch("")
}

// AssignTenantDefault changes the tenant assignment, separately from policy CRUD.
func (s *Service) AssignTenantDefault(ctx context.Context, policyName string, force bool) (*resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, err
	}

	return s.client.NewRequest(ctx).SetPathSegments([]string{"Skype.Policy", "tenants", "policies", "ApplicationAccessPolicy"}...).SetHeaders(make(http.Header)).SetBody(map[string]any{"policyName": policyName, "forceSwitchPresent": force}).SetResult(nil).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "Grant-CsApplicationAccessPolicy").Patch("")
}

// AssignToGroup returns the native operation receipt on 202 and nil on 204.
// An explicit priority, including zero, is sent. The PowerShell composition omits
// zero Rank; callers mirroring that adapter should pass nil for zero.
func (s *Service) AssignToGroup(ctx context.Context, group, policyName string, priority *int) (*GroupAssignment, *resty.Response, error) {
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
	response, err := s.client.NewRequest(ctx).SetPathSegments([]string{"Skype.Policy", "groupPolicyAssignments", group, "policyTypes", "ApplicationAccessPolicy"}...).SetHeaders(make(http.Header)).SetBody(body).SetResult((&raw)).SetHeader("Accept", "application/json").SetHeader("X-MS-CmdletName", "Grant-CsApplicationAccessPolicy").Post("")
	if err != nil {
		return nil, response, err
	}
	if response.StatusCode() == http.StatusNoContent {
		return nil, response, nil
	}
	var fields map[string]json.RawMessage
	result := &GroupAssignment{}
	if len(raw) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil || json.Unmarshal(raw, result) != nil {
		return nil, response, fmt.Errorf("assignment response: %w", client.ErrDecode)
	}
	return result, response, nil
}

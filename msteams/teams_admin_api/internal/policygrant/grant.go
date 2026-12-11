// Package policygrant implements generated ConfigAPI policy grants. Compiled
// provider grants retain their separate nullable and field-casing contract.
package policygrant

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"
	"resty.dev/v3"
)

type UserAssignment struct{ Identity, PolicyName string }
type TenantAssignment struct{ PolicyName string }
type GroupGrant struct {
	ID, PolicyName string
	Rank           *int32
}
type Assignment struct {
	User   *UserAssignment
	Tenant *TenantAssignment
	Group  *GroupGrant
}
type Receipt struct {
	OperationID string          `json:"OperationId"`
	RawJSON     json.RawMessage `json:"-"`
}

// Client binds the native grant routes to the existing discovery transport.
type Client struct {
	transport               client.Client
	resource, command       string
	inputError, statusError error
}

func New(transport client.Client, resource, command string, inputError, statusError error) *Client {
	return &Client{transport: transport, resource: resource, command: command, inputError: inputError, statusError: statusError}
}

func (c *Client) do(ctx context.Context, request client.Request, result any, statuses ...int) (*resty.Response, error) {
	request.Header = configapi.CommandHeaders(c.command)
	return (c.transport).NewRequest(ctx).SetPathSegments((request).Path...).SetQueryValues((request).Query).SetHeaders((request).Header).SetBody((request).Body).SetResult(result).Execute((request).Method, (request).URL)
}

func (c *Client) User(ctx context.Context, user, policyName string) (*resty.Response, error) {
	if !identifier.Opaque(user) {
		return nil, c.inputError
	}
	return c.do(ctx, client.Request{Method: http.MethodPatch, Path: []string{"Skype.Policy", "users", user, "policies", c.resource}, Body: map[string]any{"policyName": policyName}}, nil, http.StatusOK)
}

func (c *Client) Tenant(ctx context.Context, policyName string, force bool) (*resty.Response, error) {
	return c.do(ctx, client.Request{Method: http.MethodPatch, Path: []string{"Skype.Policy", "tenants", "policies", c.resource}, Body: map[string]any{"policyName": policyName, "forceSwitchPresent": force}}, nil, http.StatusOK)
}

func (c *Client) Group(ctx context.Context, group, policyName string, priority *int32) (*Receipt, *resty.Response, error) {
	if !identifier.Opaque(group) {
		return nil, nil, c.inputError
	}
	body := map[string]any{"policyName": policyName}
	if priority != nil {
		body["priority"] = *priority
	}
	var raw json.RawMessage
	r, err := c.do(ctx, client.Request{Method: http.MethodPost, Path: []string{"Skype.Policy", "groupPolicyAssignments", group, "policyTypes", c.resource}, Body: body}, &raw, http.StatusAccepted, http.StatusNoContent)
	if err != nil {
		return nil, r, err
	}
	if r.StatusCode() == http.StatusNoContent {
		return nil, r, nil
	}
	var fields map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return nil, r, client.ErrDecode
	}
	var value Receipt
	if json.Unmarshal(raw, &value) != nil {
		return nil, r, client.ErrDecode
	}
	value.RawJSON = append(json.RawMessage(nil), raw...)
	return &value, r, nil
}

// Assign selects exactly one native request. The composite wrapper omits zero
// rank; Group preserves an explicitly supplied zero, matching the native calls.
func (c *Client) Assign(ctx context.Context, input Assignment) (*Receipt, *resty.Response, error) {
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
		return nil, nil, c.inputError
	}
	if v := input.User; v != nil {
		r, err := c.User(ctx, v.Identity, v.PolicyName)
		return nil, r, err
	}
	if v := input.Tenant; v != nil {
		r, err := c.Tenant(ctx, v.PolicyName, false)
		return nil, r, err
	}
	v := input.Group
	priority := v.Rank
	if priority != nil && *priority == 0 {
		priority = nil
	}
	return c.Group(ctx, v.ID, v.PolicyName, priority)
}

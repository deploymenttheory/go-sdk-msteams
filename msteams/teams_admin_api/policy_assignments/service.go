package policyassignments

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	wire "github.com/deploymenttheory/go-sdk-msteams/msteams/internal/response"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"resty.dev/v3"
)

// Service owns generated assignment operations. Regional OCE operations have a
// separate direct protocol; neither protocol is a Graph directory update.
type Service struct {
	scope     *client.Scope
	generated *assignmentClient
}

// backend is the collection's shared generated ConfigAPI transport.
func NewService(scope *client.Scope, backend client.Client) *Service {
	scope = scope.Bind(client.TeamsAdmin)

	backend = client.Ensure(backend)

	return &Service{scope: scope, generated: &assignmentClient{scope: scope, generated: configapi.New(backend)}}
}

func groupPath(id, policyType string) []string {
	parts := []string{"Skype.Policy", "groupPolicyAssignments", id, "policyTypes"}
	if policyType != "" {
		parts = append(parts, policyType)
	}
	return parts
}
func optionalQuery(key, value string) url.Values {
	if value == "" {
		return nil
	}
	return url.Values{key: {value}}
}
func object[T any](r []byte,

) (*T, error) {
	var value *T
	if r == nil || json.Unmarshal([]byte(r),

		&value) != nil || value == nil {
		return nil, client.ErrDecode
	}
	return value, nil
}
func array[T any](r []byte,

) ([]*T, error) {
	var value []*T
	if r == nil || json.Unmarshal([]byte(r),

		&value) != nil || value == nil {
		return nil, client.ErrDecode
	}
	return value, nil
}

// GetGroupById reads one group/policy-type assignment, including its server rank.
func (s *Service) GetGroupById(ctx context.Context, groupID, policyType string) (*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(groupID) || !policyrp.ValidIdentity(policyType) {
		return nil, nil, ErrInput
	}
	var decodedResult36 objectResult[GroupAssignment]

	r, err := s.generated.NewRequest(
		ctx,
	).SetPathSegments(groupPath(groupID,
		policyType)...).SetHeader("X-MS-CmdletName", "Get-CsGroupPolicyAssignment").SetResult(&decodedResult36).
		Execute(http.MethodGet,

			"")

	if err != nil {
		return nil, r, err
	}
	value := decodedResult36.Value

	return value, r, err
}

// ListGroup reads assignments for one group. It returns the bare response array
// without fabricated pagination, sorting or effective-policy calculations.
func (s *Service) ListGroup(ctx context.Context, groupID string) ([]*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(groupID) {
		return nil, nil, ErrInput
	}
	var decodedResult37 arrayResult[GroupAssignment]

	r, err := s.generated.NewRequest(
		ctx,
	).SetPathSegments(groupPath(groupID,
		"")...).SetHeader("X-MS-CmdletName",

		"Get-CsGroupPolicyAssignment").SetResult(&decodedResult37).
		Execute(http.
			MethodGet,
			"",
		)

	if err != nil {
		return nil, r, err
	}
	value := decodedResult37.Value

	return value, r, err
}

// ListGroupsByPolicy reads the policy-type query variant. Empty omits the query
// and requests all group assignments, matching the generated optional parameter.
func (s *Service) ListGroupsByPolicy(ctx context.Context, policyType string) ([]*GroupAssignment, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	var decodedResult38 arrayResult[GroupAssignment]

	r, err := s.generated.NewRequest(
		ctx,
	).SetPathSegments([]string{"Skype.Policy",
		"groupPolicyAssignments",
	}...).SetQueryValues(optionalQuery("policyType", policyType)).
		SetHeader("X-MS-CmdletName", "Get-CsGroupPolicyAssignment").SetResult(&decodedResult38).
		Execute(
			http.MethodGet,
			"")

	if err != nil {
		return nil, r, err
	}
	value := decodedResult38.Value

	return value, r, err
}

// GetUser reads server-reported effective policies and ordered source entries.
// PolicyType empty omits the query. It never infers precedence from source order.
func (s *Service) GetUser(ctx context.Context, identity, policyType string) ([]*EffectivePolicy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(identity) {
		return nil, nil, ErrInput
	}
	var decodedResult39 arrayResult[EffectivePolicy]

	r, err := s.generated.NewRequest(
		ctx,
	).SetPathSegments([]string{"Skype.User",
		"users",
		identity,
		"policies",
	}...).SetQueryValues(optionalQuery("policyType", policyType)).SetHeader("X-MS-CmdletName", "Get-CsUserPolicyAssignment").SetResult(&decodedResult39).
		Execute(http.
			MethodGet, "")

	if err != nil {
		return nil, r, err
	}
	value := decodedResult39.Value

	return value, r, err
}

func (s *Service) groupWrite(ctx context.Context, method, command, groupID, policyType string, settings *GroupSettings, status int) (*OperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(groupID) || !policyrp.ValidIdentity(policyType) {
		return nil, nil, ErrInput
	}
	request := client.Request{Method: method, Path: groupPath(groupID, policyType)}
	if settings != nil {
		body, err := json.Marshal(settings)
		if err != nil {
			return nil, nil, ErrInput
		}
		request.Body = json.RawMessage(body)
	}
	r, err := s.generated.NewRequest(ctx).SetPathSegments(request.Path...).SetQueryValues(request.Query).SetHeaders(request.Header).SetBody(request.Body).SetHeader("X-MS-CmdletName",

		command).Execute(request.Method, request.URL)

	if err != nil {
		return nil, r, err
	}
	result, err := operation(r)
	return result, r, err
}

// CreateGroup requires a bound nonempty PolicyName and preserves whitespace.
// It submits the evidenced PUT once. A 201 may carry an operation ID; a 204
// has no operation body. No read-back or propagation wait runs implicitly.
func (s *Service) CreateGroup(ctx context.Context, groupID, policyType string, settings GroupSettings) (*OperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	name, set := settings.PolicyName.Value()
	if !set || name == "" {
		return nil, nil, ErrInput
	}
	result, receipt, err := s.groupWrite(ctx, http.MethodPut, "New-CsGroupPolicyAssignment", groupID, policyType, &settings, http.StatusCreated)
	return wire.ReadCreatedWith(ctx, result, receipt, err, func(ctx context.Context) (*OperationResult, error) {
		assignment, _, err := s.GetGroupById(ctx, groupID, policyType)
		if err != nil {
			return nil, err
		}
		if assignment == nil || assignment.PolicyName == nil || !strings.EqualFold(*assignment.PolicyName, name) {
			return nil, client.ErrDecode
		}
		if rank, set := settings.Priority.Value(); set && (assignment.Priority == nil || *assignment.Priority != rank) {
			return nil, client.ErrDecode
		}
		return &OperationResult{Assignment: assignment, RawFields: assignment.RawFields}, nil
	})
}

// UpdateGroupById is an additional native operation backed by the pinned generated
// GroupSetPolicyAssignment method. It has no exported baseline command claim.
func (s *Service) UpdateGroupById(ctx context.Context, groupID, policyType string, settings GroupSettings) (*OperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.groupWrite(ctx, http.MethodPatch, "Set-CsGroupPolicyAssignment", groupID, policyType, &settings, http.StatusAccepted)
}

func (s *Service) DeleteGroupById(ctx context.Context, groupID, policyType string) (*OperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.groupWrite(ctx, http.MethodDelete, "Remove-CsGroupPolicyAssignment", groupID, policyType, nil, http.StatusAccepted)
}

func operation(r *resty.Response) (*OperationResult, error) {
	if r.StatusCode() == http.StatusNoContent {
		return nil, nil
	}
	result := &OperationResult{}
	if json.Unmarshal(r.Bytes(), &result.RawFields) != nil || result.RawFields == nil {
		return result, client.ErrDecode
	}
	if value, ok := result.RawFields["OperationId"]; ok {
		var id *string
		if json.Unmarshal(value, &id) != nil {
			return result, client.ErrDecode
		}
		result.OperationID = id
	}
	return result, nil
}

func (s *Service) GetBatchById(ctx context.Context, id string) (*BatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !policyrp.ValidIdentity(id) {
		return nil, nil, ErrInput
	}
	var decodedResult40 objectResult[BatchStatus]

	r, err := s.generated.NewRequest(
		ctx,
	).SetPathSegments([]string{"Skype.Policy",
		"assignments",
		"operations",

		id}...).SetHeader("X-MS-CmdletName", "Get-CsBatchPolicyAssignmentOperation").SetResult(&decodedResult40).
		Execute(http.MethodGet, "")

	if err != nil {
		return nil, r, err
	}
	value := decodedResult40.Value

	return value, r, err
}

func (s *Service) ListBatches(ctx context.Context, status string) ([]*BatchStatus, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	var decodedResult41 arrayResult[BatchStatus]

	r, err := s.generated.NewRequest(
		ctx,
	).SetPathSegments([]string{"Skype.Policy",
		"assignments",
		"operations",
	}...).SetQueryValues(optionalQuery("status", status)).
		SetHeader("X-MS-CmdletName",
			"Get-CsBatchPolicyAssignmentOperation").SetResult(&decodedResult41).
		Execute(http.
			MethodGet, "")

	if err != nil {
		return nil, r, err
	}
	value := decodedResult41.Value

	return value, r, err
}

// CreateBatch submits once, preserving identity order and duplicates. Required
// Identities must be supplied; a non-nil empty collection is allowed by the
// pinned command. Successful submission does not imply per-user success.
func (s *Service) CreateBatch(ctx context.Context, input BatchCreateRequest) (*OperationResult, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if input.Identities == nil {
		return nil, nil, ErrInput
	}
	body, err := json.Marshal(input)
	if err != nil {
		return nil, nil, ErrInput
	}
	r, err := s.generated.NewRequest(ctx).SetPathSegments([]string{"Skype.Policy", "assignments", "operations"}...).SetQueryValues(optionalQuery("operationName",
		input.
			OperationName,
	)).SetBody(json.RawMessage(body)).SetHeader("X-MS-CmdletName",

		"New-CsBatchPolicyAssignmentOperation").Execute(http.MethodPost,
		"")

	if err != nil {
		return nil, r, err
	}
	result, err := operation(r)
	return result, r, err
}

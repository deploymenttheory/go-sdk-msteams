package assignmentmigration

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policytransport"
	"resty.dev/v3"
)

var groupGUID = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

// Service binds direct ConfigAPI GPA operations. It never performs generated
// forest discovery, resolves group IDs through Graph or guesses a feature flight.
type Service struct{ client *policytransport.Client }

func NewService(scope *client.Scope) *Service { return &Service{client: policytransport.New(scope)} }

func validID(value string) bool {
	return strings.TrimSpace(value) != "" && value != "." && value != ".." && !strings.ContainsRune(value, '\\') && !strings.ContainsFunc(value, unicode.IsControl)
}
func path(parts ...string) []string {
	return append([]string{"Skype.Policy", "groupPolicyAssignments"}, parts...)
}

func decode[T any](response []byte,

) (*T, error) {
	if response == nil {
		return nil, client.ErrDecode
	}
	var value *T
	if json.Unmarshal([]byte(response),

		&value) != nil {
		return nil, client.ErrDecode
	}
	return value, nil
}
func decodeList[T any](response []byte,

) ([]*T, error) {
	if response == nil {
		return nil, client.ErrDecode
	}
	var values []*T
	if json.Unmarshal([]byte(response),

		&values) != nil {
		return nil, client.ErrDecode
	}
	return values, nil
}

// GetById reads one opaque migration ID. Empty is not a list alias; callers
// choose List explicitly. Returned state never triggers polling or completion.
func (s *Service) GetById(ctx context.Context, id string) (*Job, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validID(id) {
		return nil, nil, ErrInput
	}
	var decodedResult24 decodeResult[Job]

	r, err := s.client.NewRequest(
		ctx,
	).SetHeader("X-MS-CmdletName",
		"Get-DirectToGroupAssignmentsMigrationStatus",
	).SetPathSegments(path("directAssignmentsMigration",

		id)...).
		SetResult(&decodedResult24).
		Get("")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult24.Value

	return v, r, err
}

// List reads one bare migration array without a fabricated cursor or envelope.
// Non-success/malformed responses remain errors instead of PowerShell messages.
func (s *Service) List(ctx context.Context) ([]*Job, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}
	var decodedResult25 decodeListResult[Job]

	r, err := s.client.NewRequest(
		ctx,
	).SetHeader("X-MS-CmdletName",
		"Get-DirectToGroupAssignmentsMigrationStatus",
	).SetPathSegments(path("directAssignmentsMigration")...,
	).SetResult(&decodedResult25).
		Get("")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult25.Value

	return v, r, err
}

func threshold(options RecommendationOptions) url.Values {
	value := "500"
	if options.GroupThreshold != nil {
		value = *options.GroupThreshold
	}
	return url.Values{"groupThreshold": {value}}
}

func (s *Service) RecommendationsByPolicyType(ctx context.Context, entityType string, options RecommendationOptions) ([]*PolicyTypeRecommendation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validID(entityType) {
		return nil, nil, ErrInput
	}
	var decodedResult26 decodeListResult[PolicyTypeRecommendation]

	r, err := s.client.NewRequest(
		ctx,
	).SetHeader("X-MS-CmdletName",
		"Get-GroupAssignmentRecommendationsPerPolicyType",
	).SetPathSegments(path(entityType, "recommendations")...,
	).SetQueryValues(threshold(options)).SetResult(&decodedResult26).
		Get("")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult26.Value

	return v, r, err
}
func (s *Service) RecommendationsByPolicyName(ctx context.Context, entityType, policyType string, options RecommendationOptions) ([]*PolicyNameRecommendation, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validID(entityType) || !validID(policyType) {
		return nil, nil, ErrInput
	}
	var decodedResult27 decodeListResult[PolicyNameRecommendation]

	r, err := s.client.NewRequest(
		ctx,
	).SetHeader("X-MS-CmdletName",
		"Get-GroupAssignmentRecommendationsPerPolicyName",
	).SetPathSegments(path(entityType, "policyTypes",

		policyType,
		"recommendations")...).SetQueryValues(threshold(options)).SetResult(&decodedResult27).
		Get("")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult27.Value

	return v, r, err
}
func (s *Service) GetConflicts(ctx context.Context, groupID, policyType string) (*Conflict, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if !validID(groupID) || !validID(policyType) {
		return nil, nil, ErrInput
	}
	var decodedResult28 decodeResult[Conflict]

	r, err := s.client.NewRequest(
		ctx,
	).SetHeader("X-MS-CmdletName",
		"Get-GroupPolicyAssignmentConflict",
	).SetPathSegments(path(groupID, "policyTypes", policyType,
		"conflict",
	)...).SetResult(&decodedResult28).
		Get("")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult28.Value

	return v, r, err
}

func (s *Service) submit(ctx context.Context, operation, command string, input CreateRequest) (*Job, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if input.Authority == "" || input.PolicyType == "" || input.PolicyName == "" || !groupGUID.MatchString(input.GroupID) {
		return nil, nil, ErrInput
	}
	input.GroupID = strings.ToLower(input.GroupID)
	allow := "False"
	if input.AllowNonEmptyGroup {
		allow = "True"
	}
	var decodedResult29 decodeResult[Job]

	r, err := s.client.NewRequest(
		ctx,
	).SetHeader("X-MS-CmdletName",
		command,
	).SetPathSegments(path("directAssignmentsMigration",
		operation)...).SetQueryValues(url.
		Values{"allowNonEmptyGroup": {allow}}).SetBody(input).SetResult(&decodedResult29).
		Post("")
	if err != nil {
		return nil, r, err
	}
	v := decodedResult29.Value

	return v, r, err
}

// Create submits a migration once. HTTP acceptance does not prove migration or
// tenant convergence; no automatic retry, wait or assignment rollback occurs.
func (s *Service) Create(ctx context.Context, input CreateRequest) (*Job, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.submit(ctx, "migrate", "Invoke-StartDirectToGroupAssignmentMigration", input)
}

// ClearDirectAssignments submits the consequential cleanup action once. It is
// not migration-job Delete and never deletes a group or implicitly compensates.
func (s *Service) ClearDirectAssignments(ctx context.Context, input CreateRequest) (*Job, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.submit(ctx, "cleanup", "Invoke-ClearDirectToGroupAssignmentMigration", input)
}

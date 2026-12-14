package compliancerecording

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/configapi"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/internal/policyrp"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"resty.dev/v3"
)

const (
	policyResource      = "TeamsComplianceRecordingPolicy"
	applicationResource = "TeamsComplianceRecordingApplication"
	grantCommand        = "Grant-CsTeamsComplianceRecordingPolicy"
)

// Service manages compliance recording policies, their applications and policy
// grants. Policies and applications use the compiled policy transport; grants
// use the modern ConfigAPI transport. Construction performs no I/O.
type Service struct {
	policies     *policyrp.Resource[Policy]
	applications *policyrp.Resource[Application]
	modern       client.ServiceClient
}

// NewService binds both transports to the Teams admin scope.
// backend is the collection's shared generated ConfigAPI transport.
func NewService(scope *client.Scope, backend client.Client) *Service {
	backend = client.Ensure(backend)

	return &Service{
		policies:     policyrp.New(scope, policyResource, func(v *Policy) *string { return v.Identity }),
		applications: policyrp.New(scope, applicationResource, func(v *Application) *string { return v.Identity }),
		modern:       client.NewServiceClient(configapi.New(backend)),
	}
}

func put(body map[string]json.RawMessage, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return ErrInput
	}
	body[key] = raw
	return nil
}

func validApplications(values []*Application) bool {
	for _, value := range values {
		if value == nil || (value.ID != nil && !validID(*value.ID)) || !validPaired(value.ComplianceRecordingPairedApplications) {
			return false
		}
	}
	return true
}

func validPaired(values []*PairedApplication) bool {
	for _, value := range values {
		if value == nil || (value.ID != nil && !validID(*value.ID)) {
			return false
		}
	}
	return true
}

func policyFields(settings PolicySettings) (map[string]json.RawMessage, error) {
	if apps, ok := settings.ComplianceRecordingApplications.Value(); ok && !validApplications(apps) {
		return nil, ErrInput
	}
	body, err := policyrp.Fields(settings)
	if err != nil {
		return nil, err
	}
	// A bound nil list is an empty list, as the module's list binder sends.
	if apps, ok := settings.ComplianceRecordingApplications.Value(); ok && apps == nil {
		body["ComplianceRecordingApplications"] = json.RawMessage(`[]`)
	}
	return body, nil
}

func applicationFields(settings ApplicationSettings) (map[string]json.RawMessage, error) {
	if paired, ok := settings.ComplianceRecordingPairedApplications.Value(); ok && !validPaired(paired) {
		return nil, ErrInput
	}
	body, err := policyrp.Fields(settings)
	if err != nil {
		return nil, err
	}
	if paired, ok := settings.ComplianceRecordingPairedApplications.Value(); ok && paired == nil {
		body["ComplianceRecordingPairedApplications"] = json.RawMessage(`[]`)
	}
	return body, nil
}

// GetPolicyById reads one policy, for example "Global" or "Tag:name".
func (s *Service) GetPolicyById(ctx context.Context, identity string) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.policies.Get(ctx, identity, "Get-CsTeamsComplianceRecordingPolicy")
}

// ListPolicies reads every policy, Global first.
func (s *Service) ListPolicies(ctx context.Context) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.policies.List(ctx, "Get-CsTeamsComplianceRecordingPolicy")
}

// ListPoliciesFiltered applies the module's local Identity/Tag wildcard filter.
func (s *Service) ListPoliciesFiltered(ctx context.Context, pattern string) ([]*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.policies.ListFiltered(ctx, pattern, "Get-CsTeamsComplianceRecordingPolicy")
}

// CreatePolicy submits one POST and reads the policy back on an empty 201.
func (s *Service) CreatePolicy(ctx context.Context, identity string, settings PolicySettings, controls policy.Controls) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := policyFields(settings)
	if err != nil {
		return nil, nil, err
	}
	if err := policyrp.Identity(body, identity, policy.Field[string]{}, controls); err != nil {
		return nil, nil, err
	}
	return s.policies.Create(ctx, identity, "New-CsTeamsComplianceRecordingPolicy", body, s.ListPolicies, s.GetPolicyById)
}

// UpdatePolicyById sends one sparse PATCH with the bound settings. At
// least one setting is required; Force alone is not a change.
func (s *Service) UpdatePolicyById(ctx context.Context, identity string, settings PolicySettings, controls policy.Controls) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := policyFields(settings)
	if err != nil {
		return nil, nil, err
	}
	if len(body) == 0 {
		return nil, nil, ErrInput
	}
	if err := policyrp.Identity(body, identity, policy.Field[string]{}, controls); err != nil {
		return nil, nil, err
	}
	return s.policies.Write(ctx, identity, "Set-CsTeamsComplianceRecordingPolicy", http.MethodPatch, body)
}

// DeletePolicyById is Remove-CsTeamsComplianceRecordingPolicy.
func (s *Service) DeletePolicyById(ctx context.Context, identity string, controls policy.Controls) (*Policy, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body := map[string]json.RawMessage{}
	if err := policyrp.Identity(body, identity, policy.Field[string]{}, controls); err != nil {
		return nil, nil, err
	}
	return s.policies.Write(ctx, identity, "Remove-CsTeamsComplianceRecordingPolicy", http.MethodDelete, body)
}

// applicationIdentity builds the ParentAndRelativeKey identity "{parent}/{id}".
func applicationIdentity(parent, id string) (string, error) {
	if !validID(id) || strings.Contains(parent, "/") || !policyrp.ValidIdentity(parent) {
		return "", ErrInput
	}
	return parent + "/" + id, nil
}

// GetApplicationById reads one application by "{policy}/{id}".
func (s *Service) GetApplicationById(ctx context.Context, identity string) (*Application, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.applications.Get(ctx, identity, "Get-CsTeamsComplianceRecordingApplication")
}

// ListApplications reads every application across policies.
func (s *Service) ListApplications(ctx context.Context) ([]*Application, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	return s.applications.List(ctx, "Get-CsTeamsComplianceRecordingApplication")
}

// ListApplicationsFiltered applies the module's local Identity/Tag filter.
func (s *Service) ListApplicationsFiltered(ctx context.Context, pattern string) ([]*Application, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	if pattern == "" {
		return nil, nil, ErrInput
	}
	return s.applications.ListFiltered(ctx, pattern, "Get-CsTeamsComplianceRecordingApplication")
}

// CreateApplication is New-CsTeamsComplianceRecordingApplication
// -Identity "{policy}/{id}". The body carries Identity and the extracted Id.
// The service requires id to be an existing resource account object ID.
func (s *Service) CreateApplication(ctx context.Context, identity string, settings ApplicationSettings, controls policy.Controls) (*Application, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	parent, id, ok := strings.Cut(identity, "/")
	if !ok {
		return nil, nil, ErrInput
	}
	if _, err := applicationIdentity(parent, id); err != nil {
		return nil, nil, err
	}
	body, err := applicationFields(settings)
	if err != nil {
		return nil, nil, err
	}
	if err := put(body, "Id", id); err != nil {
		return nil, nil, err
	}
	if err := policyrp.Identity(body, identity, policy.Field[string]{}, controls); err != nil {
		return nil, nil, err
	}
	return s.applications.Create(ctx, identity, "New-CsTeamsComplianceRecordingApplication", body, s.ListApplications, s.GetApplicationById)
}

// UpdateApplicationById sends one sparse application PATCH.
func (s *Service) UpdateApplicationById(ctx context.Context, identity string, settings ApplicationSettings, controls policy.Controls) (*Application, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body, err := applicationFields(settings)
	if err != nil {
		return nil, nil, err
	}
	if len(body) == 0 {
		return nil, nil, ErrInput
	}
	if err := policyrp.Identity(body, identity, policy.Field[string]{}, controls); err != nil {
		return nil, nil, err
	}
	return s.applications.Write(ctx, identity, "Set-CsTeamsComplianceRecordingApplication", http.MethodPatch, body)
}

// DeleteApplicationById is Remove-CsTeamsComplianceRecordingApplication.
func (s *Service) DeleteApplicationById(ctx context.Context, identity string, controls policy.Controls) (*Application, *resty.Response, error) {
	if s == nil {
		_, err := client.NewRequest(ctx, nil).Get("")
		return nil, nil, err
	}

	body := map[string]json.RawMessage{}
	if err := policyrp.Identity(body, identity, policy.Field[string]{}, controls); err != nil {
		return nil, nil, err
	}
	return s.applications.Write(ctx, identity, "Remove-CsTeamsComplianceRecordingApplication", http.MethodDelete, body)
}

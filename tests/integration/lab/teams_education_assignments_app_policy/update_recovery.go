package teamseducationassignmentsapppolicyacc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_education_assignments_app_policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type educationAssignmentsPolicyCleanup struct{ service *resource.Service }

// RecoveryHandlers restores only the setting journaled by the education assignments policy scenario.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{"education-assignments-policy": educationAssignmentsPolicyCleanup{sdk.TeamsAdminAPI.TeamsEducationAssignmentsAppPolicies}}
}

func (educationAssignmentsPolicyCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}

func (educationAssignmentsPolicyCleanup) Delete(context.Context, lab.Entry) error {
	return lab.ErrUnresolved
}

func (h educationAssignmentsPolicyCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	var original struct {
		Value *string `json:"value"`
	}
	d := json.NewDecoder(bytes.NewReader(entry.Snapshot))
	d.DisallowUnknownFields()
	if entry.ResourceID != "Global" || d.Decode(&original) != nil || d.Decode(new(any)) != io.EOF || original.Value == nil || *original.Value != "Disabled" {
		return lab.ErrUnresolved
	}
	current, _, err := h.service.GetByIdentity(ctx, "Global")
	if err != nil {
		return err
	}
	if current == nil || current.Identity == nil || *current.Identity != "Global" || current.MakeCodeEnabledType == nil {
		return lab.ErrUnresolved
	}
	if *current.MakeCodeEnabledType == *original.Value {
		return nil
	}
	if *current.MakeCodeEnabledType != "Enabled" {
		return lab.ErrUnresolved
	}
	// A sparse PATCH preserves settings changed independently of this scenario.
	if _, _, err := h.service.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{MakeCodeEnabledType: policy.Set(*original.Value)}}); err != nil {
		return err
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := h.service.GetByIdentity(ctx, "Global")
		return err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && v.MakeCodeEnabledType != nil && *v.MakeCodeEnabledType == *original.Value, err
	})
}

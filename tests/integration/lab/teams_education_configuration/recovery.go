package teamseducationconfigurationacc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_education_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type educationConfigurationCleanup struct{ service *resource.Service }

// RecoveryHandlers restores only the setting journaled by the teams education configuration scenario.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{"education-configuration": educationConfigurationCleanup{sdk.TeamsAdminAPI.TeamsEducationConfigurations}}
}

func (educationConfigurationCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}

func (educationConfigurationCleanup) Delete(context.Context, lab.Entry) error {
	return lab.ErrUnresolved
}

func (h educationConfigurationCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	var original struct {
		Value *string `json:"value"`
	}
	d := json.NewDecoder(bytes.NewReader(entry.Snapshot))
	d.DisallowUnknownFields()
	if entry.ResourceID != "Global" || d.Decode(&original) != nil || d.Decode(new(any)) != io.EOF || original.Value == nil || *original.Value != "Enabled" {
		return lab.ErrUnresolved
	}
	current, _, err := h.service.GetByIdentity(ctx, "Global")
	if err != nil {
		return err
	}
	if current == nil || current.Identity == nil || *current.Identity != "Global" || current.EduGenerativeAIEnhancements == nil {
		return lab.ErrUnresolved
	}
	if *current.EduGenerativeAIEnhancements == *original.Value {
		return nil
	}
	if *current.EduGenerativeAIEnhancements != "Disabled" {
		return lab.ErrUnresolved
	}
	// A sparse PATCH preserves settings changed independently of this scenario.
	if _, _, err := h.service.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{EduGenerativeAIEnhancements: policy.Set(*original.Value)}}); err != nil {
		return err
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := h.service.GetByIdentity(ctx, "Global")
		return err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && v.EduGenerativeAIEnhancements != nil && *v.EduGenerativeAIEnhancements == *original.Value, err
	})
}

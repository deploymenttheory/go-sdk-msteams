package privacyconfigurationacc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/privacy_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type privacyConfigurationCleanup struct{ service *resource.Service }

// RecoveryHandlers restores only the setting journaled by the privacy scenario.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{"privacy-configuration": privacyConfigurationCleanup{sdk.TeamsAdminAPI.PrivacyConfigurations}}
}

func (privacyConfigurationCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}

func (privacyConfigurationCleanup) Delete(context.Context, lab.Entry) error {
	return lab.ErrUnresolved
}

func (h privacyConfigurationCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	var original struct {
		Value *bool `json:"value"`
	}
	d := json.NewDecoder(bytes.NewReader(entry.Snapshot))
	d.DisallowUnknownFields()
	if entry.ResourceID != "Global" || d.Decode(&original) != nil || d.Decode(new(any)) != io.EOF || original.Value == nil {
		return lab.ErrUnresolved
	}
	current, _, err := h.service.GetByIdentity(ctx, "Global")
	if err != nil {
		return err
	}
	if current == nil || current.Identity == nil || *current.Identity != "Global" || current.DisplayPublishedPhotoDefault == nil {
		return lab.ErrUnresolved
	}
	if *current.DisplayPublishedPhotoDefault == *original.Value {
		return nil
	}
	// A sparse PATCH preserves settings changed independently of this scenario.
	if _, _, err := h.service.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{DisplayPublishedPhotoDefault: policy.Set(*original.Value)}}); err != nil {
		return err
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := h.service.GetByIdentity(ctx, "Global")
		return err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && v.DisplayPublishedPhotoDefault != nil && *v.DisplayPublishedPhotoDefault == *original.Value, err
	})
}

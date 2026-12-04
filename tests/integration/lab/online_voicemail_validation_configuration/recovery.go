package onlinevoicemailvalidationconfigurationacc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/online_voicemail_validation_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type voicemailValidationConfigurationCleanup struct{ service *resource.Service }

// RecoveryHandlers restores only the setting journaled by the voicemail validation scenario.
func RecoveryHandlers(sdk *msteams.Client) map[string]lab.Handler {
	return map[string]lab.Handler{"voicemail-validation-config": voicemailValidationConfigurationCleanup{sdk.TeamsAdminAPI.OnlineVoicemailValidationConfigurations}, psVoicemailKind: psVoicemailHandler(sdk)}
}

func (voicemailValidationConfigurationCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}

func (voicemailValidationConfigurationCleanup) Delete(context.Context, lab.Entry) error {
	return lab.ErrUnresolved
}

func (h voicemailValidationConfigurationCleanup) Restore(ctx context.Context, entry lab.Entry) error {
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
	if current == nil || current.Identity == nil || *current.Identity != "Global" || current.AudioFileValidationEnabled == nil {
		return lab.ErrUnresolved
	}
	if *current.AudioFileValidationEnabled == *original.Value {
		return nil
	}
	// A sparse PATCH preserves settings changed independently of this scenario.
	if _, _, err := h.service.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{AudioFileValidationEnabled: policy.Set(*original.Value)}}); err != nil {
		return err
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := h.service.GetByIdentity(ctx, "Global")
		return err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && v.AudioFileValidationEnabled != nil && *v.AudioFileValidationEnabled == *original.Value, err
	})
}

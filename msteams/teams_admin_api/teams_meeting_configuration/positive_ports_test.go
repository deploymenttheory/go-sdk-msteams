package teamsmeetingconfiguration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_meeting_configuration"
)

func TestUnitPositivePortZeroRejectsBeforeHTTP(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"ClientAudioPort", "ClientAudioPortRange", "ClientVideoPort", "ClientVideoPortRange", "ClientAppSharingPort", "ClientAppSharingPortRange"} {
		t.Run(name, func(t *testing.T) {
			var settings resource.ScalarSettings
			switch name {
			case "ClientAudioPort":
				settings.ClientAudioPort = policy.Set[uint32](0)
			case "ClientAudioPortRange":
				settings.ClientAudioPortRange = policy.Set[uint32](0)
			case "ClientVideoPort":
				settings.ClientVideoPort = policy.Set[uint32](0)
			case "ClientVideoPortRange":
				settings.ClientVideoPortRange = policy.Set[uint32](0)
			case "ClientAppSharingPort":
				settings.ClientAppSharingPort = policy.Set[uint32](0)
			case "ClientAppSharingPortRange":
				settings.ClientAppSharingPortRange = policy.Set[uint32](0)
			}
			run(t, testutil.Case{Name: "primitive-positive-port", Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				_, response, err := sdk.TeamsAdminAPI.TeamsMeetingConfigurations.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{ScalarSettings: settings}})
				if !errors.Is(err, resource.ErrInput) || response != nil {
					t.Fatal("primitive zero acquired a receipt or passed validation")
				}
				return testutil.Observation{}
			}})
		})
	}
}

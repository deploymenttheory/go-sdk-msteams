package teamsappsetuppolicy_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_setup_policy"
)

// Authored responses exercise one PATCH and its result; they are not tenant fixtures.
func TestUnitAppSetupUpdateReturnsOnlyItsResponse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status int
		reply  string
		want   error
	}{
		{"resource", 200, `{"Identity":"Global","Description":null,"Future":{"value":false}}`, nil},
		{"empty", 204, "", nil},
		{"decode", 200, `[]`, client.ErrDecode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := wire("PATCH", item, "Set-CsTeamsAppSetupPolicy", json.RawMessage(`{"Identity":"Global","Description":null,"AllowSideLoading":false}`), tc.status, tc.reply)
			step.Reply.Headers.Set("Content-Type", "application/json")
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{step}, Want: testutil.Expected{Error: tc.want, Body: []byte(tc.reply)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsAppSetupPolicies.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{Description: policy.Null[string](), AllowSideLoading: policy.Set(false)}})
				if !errors.Is(err, tc.want) || response == nil {
					t.Fatal("update lost response or error")
				}
				if tc.name == "resource" {
					if value == nil || value.Identity == nil || *value.Identity != "Global" || string(value.RawFields["Description"]) != "null" || string(value.RawFields["Future"]) != `{"value":false}` {
						t.Fatal("update lost returned resource fields")
					}
				} else if value != nil {
					t.Fatal("update invented a resource")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		})
	}
}

func TestUnitAppSetupUpdateReplacesSelectedListsWithoutRead(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"AppPresetList", "PinnedAppBarApps", "PinnedMessageBarApps", "AppPresetMeetingList", "AdditionalCustomizationApps", "PinnedCallingBarApps"} {
		for _, empty := range []bool{false, true} {
			t.Run(field+map[bool]string{true: "-empty", false: "-items"}[empty], func(t *testing.T) {
				rows := `[{"Identity":null,"Id":"unit-app"},{"Identity":null,"Id":"unit-app"},null]`
				if field == "PinnedAppBarApps" || field == "PinnedMessageBarApps" {
					rows = `[{"Identity":null,"Id":"unit-app","Order":9007199254740993},{"Identity":null,"Id":"unit-app","Order":9007199254740993},null]`
				}
				if field == "AdditionalCustomizationApps" {
					rows = `[{"Identity":null,"Id":"unit-app","AdditionalCustomizationId":"unit-custom"},{"Identity":null,"Id":"unit-app","AdditionalCustomizationId":"unit-custom"},null]`
				}
				if empty {
					rows = `[]`
				}
				request := resource.UpdateRequest{}
				switch field {
				case "AppPresetList":
					var items []*resource.App
					if !empty {
						items = []*resource.App{resource.NewApp("unit-app"), resource.NewApp("unit-app"), nil}
					}
					request.AppPresetList = policy.Set(items)
				case "PinnedAppBarApps":
					var items []*resource.PinnedApp
					if !empty {
						items = []*resource.PinnedApp{resource.NewPinnedApp("unit-app", 9007199254740993), resource.NewPinnedApp("unit-app", 9007199254740993), nil}
					}
					request.PinnedAppBarApps = policy.Set(items)
				case "PinnedMessageBarApps":
					var items []*resource.PinnedApp
					if !empty {
						items = []*resource.PinnedApp{resource.NewPinnedApp("unit-app", 9007199254740993), resource.NewPinnedApp("unit-app", 9007199254740993), nil}
					}
					request.PinnedMessageBarApps = policy.Set(items)
				case "AppPresetMeetingList":
					var items []*resource.App
					if !empty {
						items = []*resource.App{resource.NewApp("unit-app"), resource.NewApp("unit-app"), nil}
					}
					request.AppPresetMeetingList = policy.Set(items)
				case "AdditionalCustomizationApps":
					var items []*resource.CustomizationApp
					if !empty {
						items = []*resource.CustomizationApp{resource.NewCustomizationApp("unit-app", "unit-custom"), resource.NewCustomizationApp("unit-app", "unit-custom"), nil}
					}
					request.AdditionalCustomizationApps = policy.Set(items)
				case "PinnedCallingBarApps":
					var items []*resource.App
					if !empty {
						items = []*resource.App{resource.NewApp("unit-app"), resource.NewApp("unit-app"), nil}
					}
					request.PinnedCallingBarApps = policy.Set(items)
				}
				body := json.RawMessage(`{"Identity":"Global","` + field + `":` + rows + `}`)
				run(t, testutil.Case{Name: field, Steps: []testutil.Exchange{wire("PATCH", item, "Set-CsTeamsAppSetupPolicy", body, 204, "")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					value, response, err := sdk.TeamsAdminAPI.TeamsAppSetupPolicies.UpdateById(ctx, "Global", request)
					if value != nil {
						t.Fatal("empty response invented a resource")
					}
					return testutil.Observation{Response: response, Err: err}
				}})
			})
		}
	}
}

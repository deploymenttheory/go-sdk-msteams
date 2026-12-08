package teamsapppermissionpolicy_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
)

// Authored responses exercise one PATCH and its result; they are not tenant fixtures.
func TestUnitAppPermissionUpdateReturnsOnlyItsResponse(t *testing.T) {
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
			step := wire("PATCH", item, "Set-CsTeamsAppPermissionPolicy", json.RawMessage(`{"Identity":"Global","Description":null}`), tc.status, tc.reply)
			step.Reply.Headers.Set("Content-Type", "application/json")
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{step}, Want: testutil.Expected{Error: tc.want, Body: []byte(tc.reply)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsAppPermissionPolicies.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{Description: policy.Null[string]()}})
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

func TestUnitAppPermissionUpdateReplacesSelectedListsWithoutRead(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"DefaultCatalogApps", "GlobalCatalogApps", "PrivateCatalogApps"} {
		for _, empty := range []bool{false, true} {
			t.Run(field+map[bool]string{true: "-empty", false: "-items"}[empty], func(t *testing.T) {
				rows := `[{"Identity":null,"Id":"unit-app"},{"Identity":null,"Id":"unit-app"},null]`
				if empty {
					rows = `[]`
				}
				request := resource.UpdateRequest{}
				switch field {
				case "DefaultCatalogApps":
					var items []*resource.CatalogApp
					if !empty {
						items = []*resource.CatalogApp{resource.NewCatalogApp("unit-app"), resource.NewCatalogApp("unit-app"), nil}
					}
					request.DefaultCatalogApps = policy.Set(items)
				case "GlobalCatalogApps":
					var items []*resource.CatalogApp
					if !empty {
						items = []*resource.CatalogApp{resource.NewCatalogApp("unit-app"), resource.NewCatalogApp("unit-app"), nil}
					}
					request.GlobalCatalogApps = policy.Set(items)
				case "PrivateCatalogApps":
					var items []*resource.CatalogApp
					if !empty {
						items = []*resource.CatalogApp{resource.NewCatalogApp("unit-app"), resource.NewCatalogApp("unit-app"), nil}
					}
					request.PrivateCatalogApps = policy.Set(items)
				}
				body := json.RawMessage(`{"Identity":"Global","` + field + `":` + rows + `}`)
				run(t, testutil.Case{Name: field, Steps: []testutil.Exchange{wire("PATCH", item, "Set-CsTeamsAppPermissionPolicy", body, 204, "")}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					value, response, err := sdk.TeamsAdminAPI.TeamsAppPermissionPolicies.UpdateById(ctx, "Global", request)
					if value != nil {
						t.Fatal("empty response invented a resource")
					}
					return testutil.Observation{Response: response, Err: err}
				}})
			})
		}
	}
}

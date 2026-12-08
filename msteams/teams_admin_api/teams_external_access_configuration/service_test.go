package teamsexternalaccessconfiguration_test

import (
	"context"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	config "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_external_access_configuration"
)

func TestUnitTypedProviderDispatch(t *testing.T) {
	t.Parallel()

	seen := 0
	for _, f := range requestInputs(t) {
		if !strings.HasPrefix(f.Name, "external-") {
			continue
		}
		seen++

		for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
			c := testutil.Case{Name: f.Name + "-" + string(mode), Mode: mode, Steps: []testutil.Exchange{exchange(f)}}
			// These retained vectors prove rejected request bytes, not decoding.
			if f.Status != 400 || f.Response != "" {
				t.Fatal("rejected-wire vector unexpectedly contains a response contract")
			}
			c.Want = testutil.Expected{APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 400}}
			c.Invoke = func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				s := sdk.TeamsAdminAPI.TeamsExternalAccessConfigurations
				if strings.HasSuffix(f.Name, "-list") && f.Name != "external-null-list" {
					_, r, e := s.List(ctx)

					return testutil.Observation{Response: r, Err: e}
				}
				if f.Request.Method == "PATCH" {
					_, r, e := s.UpdateById(ctx, scoped, config.UpdateRequest{Settings: config.Settings{Fields: config.Fields{BlockExternalUserAccess: policy.Null[bool]()}, BlockedUsers: policy.Strings()}})

					return testutil.Observation{Response: r, Err: e}
				}
				_, r, e := s.GetById(ctx, scoped)

				return testutil.Observation{Response: r, Err: e}
			}
			run(t, c)
		}
	}
	if seen != 4 {
		t.Fatal("provider fixture count differs")
	}
}

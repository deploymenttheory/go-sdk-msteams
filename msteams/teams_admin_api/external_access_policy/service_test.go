package externalaccesspolicy_test

import (
	"context"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	external "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/external_access_policy"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func TestUnitExternalAccessTypedProviderDispatch(t *testing.T) {
	t.Parallel()

	seen := 0
	for _, f := range requestInputs(t) {
		if strings.HasPrefix(f.Name, "acs-") || strings.HasPrefix(f.Name, "external-") {
			continue
		}
		seen++

		switch f.Request.Method {
		case "POST":
		case "PATCH":

		case "DELETE":

		}
		for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
			c := testutil.Case{Name: f.Name + "-" + string(mode), Mode: mode, Steps: []testutil.Exchange{exchange(f)}}
			// Retained rejected-wire vectors do not exercise result decoding.
			if f.Status != 400 || f.Response != "" {
				t.Fatal("rejected-wire vector unexpectedly contains a response contract")
			}
			c.Want = testutil.Expected{APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 400}}
			c.Invoke = func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				s := sdk.TeamsAdminAPI.ExternalAccessPolicies
				if f.Name == "list" || f.Name == "list-envelope" {
					_, r, e := s.List(ctx)

					return testutil.Observation{Response: r, Err: e}
				}
				var rErr error
				if f.Name == "delete" || f.Name == "delete-force-false" || f.Name == "delete-denied" {
					controls := policy.Controls{}
					if f.Name == "delete-force-false" {
						no := false
						controls.Force = &no
					}
					r, e := s.DeleteById(ctx, scoped, controls)
					return testutil.Observation{Response: r, Err: e}
				}
				if f.Name == "create" {
					value, r, e := s.Create(ctx, external.CreateRequest{Identity: scoped, Settings: external.Settings{Fields: external.Fields{Description: policy.Set(""), EnableFederationAccess: policy.Set(false)}}})
					return testutil.Observation{Value: value, Response: r, Err: e}
				}
				if f.Name == "update" {
					_, r, e := s.UpdateById(ctx, scoped, external.UpdateRequest{Settings: external.Settings{Fields: external.Fields{Description: policy.Set(""), EnableFederationAccess: policy.Set(false)}}})

					return testutil.Observation{Response: r, Err: e}
				}
				if f.Name == "user" {
					value, r, e := s.AssignUser(ctx, "user/fixture", nil)
					return testutil.Observation{Value: value, Response: r, Err: e}
				}
				if f.Name == "tenant" {
					empty := ""
					value, r, e := s.AssignTenantDefault(ctx, &empty, false)
					return testutil.Observation{Value: value, Response: r, Err: e}
				}
				if f.Name == "group" || f.Name == "group-accepted-opaque" {
					value, r, e := s.AssignGroup(ctx, "group/fixture", nil, -1)

					return testutil.Observation{Value: value, Response: r, Err: e}
				}
				id := scoped
				if f.Name == "read-tagged" {
					id = "tag:Fixture / Policy"
				}
				_, r, rErr := s.GetById(ctx, id)

				return testutil.Observation{Response: r, Err: rErr}
			}
			run(t, c)
		}
	}
	if seen != 16 {
		t.Fatal("external provider fixture count differs")
	}
}

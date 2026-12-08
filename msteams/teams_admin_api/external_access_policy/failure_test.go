package externalaccesspolicy_test

import (
	"context"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	external "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/external_access_policy"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func TestUnitAssignmentsAndMutationsRejectInvalidInputBeforeTokens(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "invalid-scope-and-input", Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		s := sdk.TeamsAdminAPI.ExternalAccessPolicies
		for _, input := range []policy.Assignment{{}, {User: &policy.UserAssignment{}, Tenant: &policy.TenantAssignment{}}, {User: &policy.UserAssignment{Identity: ""}}, {Group: &policy.GroupAssignment{ID: ""}}} {
			if _, _, e := s.Assign(ctx, input); !errors.Is(e, policy.ErrInput) {
				return testutil.Observation{Err: errors.New("invalid scope accepted")}
			}
		}
		for _, id := range []string{"", " ", ".", "..", "bad\\id", "bad\nidentity", "scope/..", "/empty-scope", "scope/"} {
			if _, _, e := s.GetById(ctx, id); !errors.Is(e, policy.ErrInput) {
				return testutil.Observation{Err: errors.New("invalid read identity accepted")}
			}
		}
		for _, input := range []external.UpdateRequest{{}, {Controls: policy.Controls{Force: new(bool)}}} {
			if _, _, e := s.UpdateById(ctx, "Global", input); !errors.Is(e, policy.ErrInput) {
				return testutil.Observation{Err: errors.New("empty/invalid update accepted")}
			}
		}
		if _, _, e := s.UpdateById(ctx, "Global", external.UpdateRequest{}); !errors.Is(e, policy.ErrInput) {
			return testutil.Observation{Err: errors.New("empty patch accepted")}
		}
		if _, _, e := s.Create(ctx, external.CreateRequest{}); !errors.Is(e, policy.ErrInput) {
			return testutil.Observation{Err: errors.New("empty create identity accepted")}
		}
		if _, e := s.DeleteById(ctx, "", policy.Controls{}); !errors.Is(e, policy.ErrInput) {
			return testutil.Observation{Err: errors.New("empty delete identity accepted")}
		}
		if _, _, e := s.ListFiltered(ctx, "[broken"); !errors.Is(e, policy.ErrInput) {
			return testutil.Observation{Err: errors.New("invalid filter accepted")}
		}
		c, cancel := context.WithCancel(ctx)
		cancel()
		if _, _, e := s.List(c); !errors.Is(e, context.Canceled) {
			return testutil.Observation{Err: errors.New("cancellation lost")}
		}
		return testutil.Observation{}
	}})
}

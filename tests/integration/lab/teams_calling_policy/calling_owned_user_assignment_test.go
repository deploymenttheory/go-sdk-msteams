package teamscallingpolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	calling "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_calling_policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// TestAccCallingPolicyOwnedUserBaseline restores a same-run owned Direct A after
// B. Its sole durable restore intent always returns to the actual empty original;
// it does not qualify interrupted recovery of a pre-existing nonempty assignment.
func TestAccCallingPolicyOwnedUserBaseline(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid lab configuration")
	}
	if err := cfg.Require(lab.Mutation); errors.Is(err, lab.ErrDisabled) {
		t.Skip("owned calling user baseline requires mutation opt-in and the dedicated fixture")
	} else if err != nil {
		t.Fatal("invalid owned calling user baseline enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("owned calling user baseline requires the pinned PowerShell oracle")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	raw, err := labkit.PrivateFile(os.Getenv("MSTEAMS_LAB_USER_FIXTURE_FILE"))
	if err != nil {
		t.Fatal("explicit private calling user fixture is required")
	}
	defer clear(raw)
	fixture, err := decodeCallingUserFixture(raw, binding)
	if err != nil {
		t.Fatal("calling user fixture ownership or tenant binding differs")
	}
	h := callingOwnedUserCleanup{callingUserAssignmentCleanup{sdk, fixture.UserID}}
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("owned calling user journal unavailable")
	}
	handlers := FixtureRecoveryHandlers(t, sdk, binding)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("owned calling user cleanup unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("owned calling user journal close failed")
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	compare := func(values []*assignments.EffectivePolicy) []callingUserPolicy {
		t.Helper()
		projection, err := projectCallingUserBaseline(values)
		if err != nil || !reflect.DeepEqual(projection, callingUserBaselineOracle(t, ctx, fixture)) {
			t.Fatal("owned calling user SDK and PowerShell projections differ")
		}
		t.Log("PowerShell 8.1.0 / Go owned calling user baseline parity: passed")
		return projection
	}
	before, err := h.read(ctx)
	if err != nil || len(before) != 0 {
		t.Fatal("owned user must have no pre-existing effective calling assignment")
	}
	compare(before)
	a, err := journal.FixtureName("calling-baseline-a")
	if err != nil {
		t.Fatal("owned calling policy A name unavailable")
	}
	b, err := journal.FixtureName("calling-baseline-b")
	if err != nil {
		t.Fatal("owned calling policy B name unavailable")
	}
	for _, name := range []string{a, b} {
		id, err := journal.PlanCreate("owned-user-calling-policy", name)
		if err != nil {
			t.Fatal("owned calling policy creation intent unavailable")
		}
		description := "SDK lab non-default initial description"
		_, response, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.CreateByIdentity(ctx, name, calling.CreateRequest{Settings: calling.Settings{Description: policy.Set(description), AllowPrivateCalling: policy.Set(false)}})
		if err != nil {
			labkit.LogAccessResponse(t, response, err)
			t.Fatal("owned calling policy creation failed")
		}
		identity := ""
		if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
			value, _, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.GetByIdentity(ctx, name)
			if labkit.IsHTTP(err, 404) {
				return false, nil
			}
			matched := err == nil && value != nil && value.Identity != nil && labkit.SamePolicyName(*value.Identity, name) && value.Description != nil && *value.Description == description && value.AllowPrivateCalling != nil && !*value.AllowPrivateCalling
			if matched {
				identity = *value.Identity
			}
			return matched, err
		}); err != nil {
			t.Fatal("owned calling policy read-back did not converge")
		}
		if err := journal.Applied(id, identity); err != nil {
			t.Fatal("owned calling policy receipt not journaled")
		}
	}
	current, err := h.read(ctx)
	if err != nil || len(current) != 0 {
		t.Fatal("calling user assignment changed before owned seed")
	}
	snapshot, err := json.Marshal(callingOwnedUserSnapshot{Before: before, UserID: fixture.UserID, PolicyA: a, PolicyB: b})
	if err != nil {
		t.Fatal("owned calling original snapshot unavailable")
	}
	intent, err := journal.PlanRestore("calling-owned-user-restore", fixture.UserID, snapshot)
	if err != nil {
		t.Fatal("original empty restoration intent unavailable")
	}
	observe := func(name string) []*assignments.EffectivePolicy {
		t.Helper()
		var observed []*assignments.EffectivePolicy
		if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
			values, err := h.read(ctx)
			if err != nil {
				return false, err
			}
			if ownedCallingBaselineAssignment(values, name) {
				observed = values
				return true, nil
			}
			if len(values) == 0 || ownedCallingBaselineAssignment(values, a) || ownedCallingBaselineAssignment(values, b) {
				return false, nil
			}
			return false, lab.ErrUnresolved
		}); err != nil {
			t.Fatal("owned calling direct assignment did not converge")
		}
		return observed
	}
	if err := h.grant(ctx, &a); err != nil {
		t.Fatal("owned calling seed grant failed")
	}
	baseline := observe(a)
	baselineProjection := compare(baseline)
	if err := journal.Applied(intent, fixture.UserID); err != nil {
		t.Fatal("original restoration receipt not journaled")
	}
	t.Log("owned calling user baseline A/read-back: passed")
	current, err = h.read(ctx)
	currentProjection, projectionErr := projectCallingUserBaseline(current)
	if err != nil || projectionErr != nil || !ownedCallingBaselineAssignment(current, a) || !reflect.DeepEqual(currentProjection, baselineProjection) {
		t.Fatal("calling user assignment changed before owned replacement")
	}
	// No automatic replay: an ambiguous B response fails qualification immediately;
	// the already durable outer intent handles either exact owned policy on cleanup.
	if err := h.grant(ctx, &b); err != nil {
		t.Fatal("owned calling replacement grant failed or ambiguous")
	}
	compare(observe(b))
	t.Log("owned calling user replacement B/read-back: passed")
	if err := h.restoreOwnedBaseline(ctx, a, b, baseline); err != nil {
		t.Fatal("owned nonempty calling baseline restoration failed")
	}
	if !reflect.DeepEqual(compare(observe(a)), baselineProjection) {
		t.Fatal("restored owned A projection differs from actual baseline")
	}
	t.Log("owned calling user nonempty baseline restoration: passed")
	if err := h.Restore(ctx, lab.Entry{ResourceID: fixture.UserID, Snapshot: snapshot}); err != nil {
		t.Fatal("original empty calling assignment restoration failed")
	}
	restored, err := h.read(ctx)
	if err != nil || len(restored) != 0 {
		t.Fatal("original empty calling assignment not independently restored")
	}
	compare(restored)
	t.Log("owned calling user original empty restoration: passed")
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("owned calling user cleanup incomplete")
	}
	t.Log("owned calling user cleanup: passed")
}

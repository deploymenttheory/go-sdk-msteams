package teamscallingpolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	calling "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_calling_policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// TestAccCallingPolicyUserAssignment only grants a journal-owned policy to the
// dedicated fixture after fresh SDK/pinned reads confirm the same-run empty state.
// A null clear removes that owned direct grant; no literal Global is assigned.
func TestAccCallingPolicyUserAssignment(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid lab configuration")
	}
	if err := cfg.Require(lab.Mutation); errors.Is(err, lab.ErrDisabled) {
		t.Skip("calling user assignment requires explicit mutation opt-in and a private fixture")
	} else if err != nil {
		t.Fatal("invalid calling user assignment enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("calling user assignment requires the pinned PowerShell oracle")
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
	handler := callingUserAssignmentCleanup{sdk, fixture.UserID}
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private calling user recovery journal unavailable")
	}
	handlers := map[string]lab.Handler{"calling-user-assignment": handler, "user-calling-policy": callingUserOwnedPolicyCleanup{callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies}, handler}}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("calling user assignment cleanup unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("calling user assignment recovery journal close failed")
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	compare := func(values []*assignments.EffectivePolicy) {
		t.Helper()
		projected, err := projectCallingUserBaseline(values)
		if err != nil {
			t.Fatal("calling user assignment projection is incomplete")
		}
		if !reflect.DeepEqual(projected, callingUserBaselineOracle(t, ctx, fixture)) {
			t.Fatal("SDK and PowerShell calling user assignment projections differ")
		}
		t.Log("PowerShell 8.1.0 / Go user assignment parity: passed")
	}
	before, err := handler.read(ctx)
	if err != nil || len(before) != 0 {
		labkit.LogAccessResponse(t, nil, err)
		t.Fatal("owned user must have no pre-existing effective calling assignment")
	}
	compare(before)
	name, err := journal.FixtureName("calling-user-policy")
	if err != nil {
		t.Fatal("calling user policy fixture name unavailable")
	}
	entry, err := journal.PlanCreate("user-calling-policy", name)
	if err != nil {
		t.Fatal("calling user policy creation intent unavailable")
	}
	description := "SDK lab non-default initial description"
	_, response, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.CreateByIdentity(ctx, name, calling.CreateRequest{Settings: calling.Settings{Description: policy.Set(description), AllowPrivateCalling: policy.Set(false)}})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("owned calling user policy creation failed")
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
		t.Fatal("owned calling user policy read-back did not converge")
	}
	if err := journal.Applied(entry, identity); err != nil {
		t.Fatal("calling user policy receipt not journaled")
	}
	// Refuse a newly introduced direct/group state before the durable grant intent.
	current, err := handler.read(ctx)
	if err != nil || len(current) != 0 {
		t.Fatal("calling user assignment changed before owned grant")
	}
	snapshot, err := json.Marshal(callingUserAssignmentSnapshot{Before: before, UserID: fixture.UserID, OwnedPolicyName: name})
	if err != nil {
		t.Fatal("calling user assignment snapshot unavailable")
	}
	restore, err := journal.PlanRestore("calling-user-assignment", fixture.UserID, snapshot)
	if err != nil {
		t.Fatal("calling user restoration intent unavailable")
	}
	_, response, err = sdk.TeamsAdminAPI.TeamsCallingPolicies.AssignUser(ctx, fixture.UserID, &name)
	if err != nil || response == nil || response.Request == nil || response.Request.Method != http.MethodPatch || response.StatusCode() < 200 || response.StatusCode() >= 300 {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("owned calling user grant failed")
	}
	if err := journal.Applied(restore, fixture.UserID); err != nil {
		t.Fatal("calling user assignment receipt not journaled")
	}
	var assigned []*assignments.EffectivePolicy
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		values, err := handler.read(ctx)
		if err != nil {
			return false, err
		}
		if len(values) == 0 {
			return false, nil
		}
		if !ownedCallingUserAssignment(values, name) {
			return false, lab.ErrUnresolved
		}
		assigned = values
		return true, nil
	}); err != nil {
		t.Fatal("owned calling user direct assignment did not converge")
	}
	compare(assigned)
	t.Log("user policy assignment/read-back: passed")
	// The same fail-closed handler clears only this exact owned Direct assignment.
	if err := handler.Restore(ctx, lab.Entry{ResourceID: fixture.UserID, Snapshot: snapshot}); err != nil {
		t.Fatal("owned calling user clear/restoration failed")
	}
	restored, err := handler.read(ctx)
	if err != nil || len(restored) != 0 {
		t.Fatal("calling user original empty assignment was not restored")
	}
	compare(restored)
	t.Log("user policy clear/restoration: passed")
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("calling user restoration or guarded policy cleanup incomplete")
	}
	t.Log("user assignment cleanup: passed")
}

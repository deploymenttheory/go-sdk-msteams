package teamseducationassignmentsapppolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_education_assignments_app_policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func educationAssignmentsUpdateProjection(v *resource.Policy) map[string]any {
	return map[string]any{"ParentDigestEnabledType": v.ParentDigestEnabledType, "MakeCodeEnabledType": v.MakeCodeEnabledType, "TurnItInEnabledType": v.TurnItInEnabledType, "TurnItInApiUrl": v.TurnItInAPIURL, "TurnItInApiKey": v.TurnItInAPIKey}
}

// TestAccEducationAssignmentsPolicyUpdateRestore requires explicit consequential configuration update opt-in.
// Current-value preconditions are checked before any mutation is journaled.
// Only the selected setting is changed; unrelated settings must survive unchanged.
func TestAccEducationAssignmentsPolicyUpdateRestore(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid education assignments policy mutation configuration")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("education assignments policy update requires explicit consequential mutation opt-in")
	} else if err != nil {
		t.Fatal("invalid education assignments policy mutation enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("education assignments update requires pinned read comparisons")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	s := sdk.TeamsAdminAPI.TeamsEducationAssignmentsAppPolicies
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	before, response, err := s.GetByIdentity(ctx, "Global")
	if err != nil || before == nil || before.Identity == nil || *before.Identity != "Global" || before.MakeCodeEnabledType == nil || *before.MakeCodeEnabledType != "Disabled" {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("education assignments MakeCodeEnabledType original must be Disabled; update refused")
	}
	compare := func(v *resource.Policy) {
		tenant, _, ok := strings.Cut(binding, "|")
		if !ok || !labkit.SameProjection(educationAssignmentsUpdateProjection(v), educationAssignmentsOracle(t, ctx, tenant).Settings) {
			t.Fatal("Go and PowerShell education assignments policy getters differ")
		}
		t.Log("PowerShell 8.1.0 / Go configuration read parity: passed")
	}
	compare(before)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private education assignments policy recovery journal unavailable")
	}
	handlers := RecoveryHandlers(sdk)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("education assignments policy restoration unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("education assignments policy journal close failed")
		}
	})
	snapshot, err := json.Marshal(map[string]string{"value": *before.MakeCodeEnabledType})
	if err != nil {
		t.Fatal("education assignments policy original could not be journaled")
	}
	entry, err := journal.PlanRestore("education-assignments-policy", "Global", snapshot)
	if err != nil {
		t.Fatal("education assignments policy restore intent not journaled")
	}
	want := "Enabled"
	_, response, err = s.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{MakeCodeEnabledType: policy.Set(want)}})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("education assignments policy update failed; restoration intent retained")
	}
	if err := journal.Applied(entry, "Global"); err != nil {
		t.Fatal("education assignments policy update receipt not journaled")
	}
	expected := educationAssignmentsUpdateProjection(before)
	expected["MakeCodeEnabledType"] = &want
	var updated *resource.Policy
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := s.GetByIdentity(ctx, "Global")
		matched := err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && labkit.SameProjection(expected, educationAssignmentsUpdateProjection(v))
		if matched {
			updated = v
		}
		return matched, err
	}); err != nil {
		t.Fatal("education assignments policy update and omitted settings did not persist")
	}
	t.Log("configuration update/read-back and omission: passed")
	compare(updated)
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("education assignments policy original restoration failed")
	}
	restored, _, err := s.GetByIdentity(ctx, "Global")
	if err != nil || restored == nil || restored.Identity == nil || *restored.Identity != "Global" || !labkit.SameProjection(educationAssignmentsUpdateProjection(before), educationAssignmentsUpdateProjection(restored)) {
		t.Fatal("education assignments policy original state not independently restored")
	}
	compare(restored)
	t.Log("configuration restoration/read-back: passed")
}

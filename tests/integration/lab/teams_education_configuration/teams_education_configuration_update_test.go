package teamseducationconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_education_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func educationConfigurationUpdateProjection(v *resource.Configuration) map[string]any {
	return map[string]any{"ParentGuardianPreferredContactMethod": v.ParentGuardianPreferredContactMethod, "EduGenerativeAIEnhancements": v.EduGenerativeAIEnhancements, "UpdateParentInformation": v.UpdateParentInformation}
}

// TestAccEducationConfigurationUpdateRestore requires explicit consequential configuration update opt-in.
// Current-value preconditions are checked before any mutation is journaled.
// Only the selected setting is changed; unrelated settings must survive unchanged.
func TestAccEducationConfigurationUpdateRestore(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid teams education configuration mutation configuration")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("teams education configuration update requires explicit consequential mutation opt-in")
	} else if err != nil {
		t.Fatal("invalid teams education configuration mutation enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("configuration update requires pinned read comparisons before mutation")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	s := sdk.TeamsAdminAPI.TeamsEducationConfigurations
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	before, response, err := s.GetByIdentity(ctx, "Global")
	if err != nil || before == nil || before.Identity == nil || *before.Identity != "Global" || before.EduGenerativeAIEnhancements == nil || *before.EduGenerativeAIEnhancements != "Enabled" {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("configuration EduGenerativeAIEnhancements original must be Enabled; update refused")
	}
	compare := func(v *resource.Configuration) {
		tenant, _, ok := strings.Cut(binding, "|")
		if !ok || !labkit.SameProjection(educationConfigurationUpdateProjection(v), educationConfigurationOracle(t, ctx, tenant).Settings) {
			t.Fatal("Go and PowerShell teams education configuration getters differ")
		}
		t.Log("PowerShell 8.1.0 / Go configuration read parity: passed")
	}
	compare(before)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private teams education configuration recovery journal unavailable")
	}
	handlers := RecoveryHandlers(sdk)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("teams education configuration restoration unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("teams education configuration journal close failed")
		}
	})
	snapshot, err := json.Marshal(map[string]string{"value": *before.EduGenerativeAIEnhancements})
	if err != nil {
		t.Fatal("teams education configuration original could not be journaled")
	}
	entry, err := journal.PlanRestore("education-configuration", "Global", snapshot)
	if err != nil {
		t.Fatal("teams education configuration restore intent not journaled")
	}
	want := "Disabled"
	_, response, err = s.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{EduGenerativeAIEnhancements: policy.Set(want)}})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("teams education configuration update failed; restoration intent retained")
	}
	if err := journal.Applied(entry, "Global"); err != nil {
		t.Fatal("teams education configuration update receipt not journaled")
	}
	expected := educationConfigurationUpdateProjection(before)
	expected["EduGenerativeAIEnhancements"] = &want
	var updated *resource.Configuration
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := s.GetByIdentity(ctx, "Global")
		matched := err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && labkit.SameProjection(expected, educationConfigurationUpdateProjection(v))
		if matched {
			updated = v
		}
		return matched, err
	}); err != nil {
		t.Fatal("teams education configuration update and omitted settings did not persist")
	}
	t.Log("configuration update/read-back and omission: passed")
	compare(updated)
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("teams education configuration original restoration failed")
	}
	restored, _, err := s.GetByIdentity(ctx, "Global")
	if err != nil || restored == nil || restored.Identity == nil || *restored.Identity != "Global" || !labkit.SameProjection(educationConfigurationUpdateProjection(before), educationConfigurationUpdateProjection(restored)) {
		t.Fatal("teams education configuration original state not independently restored")
	}
	compare(restored)
	t.Log("configuration restoration/read-back: passed")
}

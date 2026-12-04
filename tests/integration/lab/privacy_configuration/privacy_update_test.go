package privacyconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/privacy_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func privacyProjection(v *resource.Configuration) map[string]any {
	return map[string]any{"EnablePrivacyMode": v.EnablePrivacyMode, "AutoInitiateContacts": v.AutoInitiateContacts, "PublishLocationDataDefault": v.PublishLocationDataDefault, "DisplayPublishedPhotoDefault": v.DisplayPublishedPhotoDefault}
}

// TestAccPrivacyConfigurationUpdateRestore requires a separately authorized identity.
// The normal CI identity's denial is tested separately, never counted as CRUD.
func TestAccPrivacyConfigurationUpdateRestore(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid privacy mutation configuration")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("privacy update requires explicit consequential mutation opt-in")
	} else if err != nil {
		t.Fatal("invalid privacy mutation enablement")
	}
	oracle := labkit.OracleEnabled(t)
	sdk, binding, _ := labkit.SDKClient(t)
	s := sdk.TeamsAdminAPI.PrivacyConfigurations
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	before, response, err := s.GetByIdentity(ctx, "Global")
	if err != nil || before == nil || before.Identity == nil || *before.Identity != "Global" || before.DisplayPublishedPhotoDefault == nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("readable non-null original privacy setting required; mutation refused")
	}
	compare := func(v *resource.Configuration) {
		if !oracle {
			return
		}
		tenant, _, ok := strings.Cut(binding, "|")
		if !ok || !labkit.SameProjection(privacyProjection(v), privacyConfigurationOracle(t, ctx, tenant).Settings) {
			t.Fatal("Go and PowerShell privacy getters differ")
		}
		t.Log("PowerShell 8.1.0 / Go configuration read parity: passed")
	}
	compare(before)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private privacy recovery journal unavailable")
	}
	handlers := RecoveryHandlers(sdk)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("privacy restoration unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("privacy journal close failed")
		}
	})
	snapshot, err := json.Marshal(map[string]bool{"value": *before.DisplayPublishedPhotoDefault})
	if err != nil {
		t.Fatal("privacy original could not be journaled")
	}
	entry, err := journal.PlanRestore("privacy-configuration", "Global", snapshot)
	if err != nil {
		t.Fatal("privacy restore intent not journaled")
	}
	want := !*before.DisplayPublishedPhotoDefault
	_, response, err = s.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{DisplayPublishedPhotoDefault: policy.Set(want)}})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("privacy update failed; restoration intent retained")
	}
	if err := journal.Applied(entry, "Global"); err != nil {
		t.Fatal("privacy update receipt not journaled")
	}
	expected := privacyProjection(before)
	expected["DisplayPublishedPhotoDefault"] = &want
	var updated *resource.Configuration
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := s.GetByIdentity(ctx, "Global")
		matched := err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && labkit.SameProjection(expected, privacyProjection(v))
		if matched {
			updated = v
		}
		return matched, err
	}); err != nil {
		t.Fatal("privacy update and omitted settings did not persist")
	}
	t.Log("configuration update/read-back and omission: passed")
	compare(updated)
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("privacy original restoration failed")
	}
	restored, _, err := s.GetByIdentity(ctx, "Global")
	if err != nil || restored == nil || restored.Identity == nil || *restored.Identity != "Global" || !labkit.SameProjection(privacyProjection(before), privacyProjection(restored)) {
		t.Fatal("privacy original state not independently restored")
	}
	compare(restored)
	t.Log("configuration restoration/read-back: passed")
}

package teamsclientconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_client_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func clientConfigurationUpdateProjection(v *resource.Configuration) map[string]any {
	return map[string]any{"AllowEmailIntoChannel": v.AllowEmailIntoChannel, "RestrictedSenderList": v.RestrictedSenderList, "AllowDropBox": v.AllowDropBox, "AllowBox": v.AllowBox, "AllowGoogleDrive": v.AllowGoogleDrive, "AllowShareFile": v.AllowShareFile, "AllowEgnyte": v.AllowEgnyte, "AllowOrganizationTab": v.AllowOrganizationTab, "AllowSkypeBusinessInterop": v.AllowSkypeBusinessInterop, "ContentPin": v.ContentPin, "AllowResourceAccountSendMessage": v.AllowResourceAccountSendMessage, "ResourceAccountContentAccess": v.ResourceAccountContentAccess, "AllowGuestUser": v.AllowGuestUser, "AllowScopedPeopleSearchandAccess": v.AllowScopedPeopleSearchAndAccess, "AllowRoleBasedChatPermissions": v.AllowRoleBasedChatPermissions, "ExtendedWorkInfoInPeopleSearch": v.ExtendedWorkInfoInPeopleSearch, "UseUnifiedDomain": v.UseUnifiedDomain}
}

// TestAccClientConfigurationUpdateRestore requires explicit consequential configuration update opt-in.
// Current-value preconditions are checked before any mutation is journaled.
// Only the selected setting is changed; unrelated settings must survive unchanged.
func TestAccClientConfigurationUpdateRestore(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid teams client configuration mutation configuration")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("teams client configuration update requires explicit consequential mutation opt-in")
	} else if err != nil {
		t.Fatal("invalid teams client configuration mutation enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("configuration update requires pinned read comparisons before mutation")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	s := sdk.TeamsAdminAPI.TeamsClientConfigurations
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	before, response, err := s.GetByIdentity(ctx, "Global")
	if err != nil || before == nil || before.Identity == nil || *before.Identity != "Global" || before.AllowOrganizationTab == nil || !*before.AllowOrganizationTab {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("configuration AllowOrganizationTab original must be true; update refused")
	}
	compare := func(v *resource.Configuration) {
		tenant, _, ok := strings.Cut(binding, "|")
		if !ok || !labkit.SameProjection(clientConfigurationUpdateProjection(v), clientConfigurationOracle(t, ctx, tenant).Settings) {
			t.Fatal("Go and PowerShell teams client configuration getters differ")
		}
		t.Log("PowerShell 8.1.0 / Go configuration read parity: passed")
	}
	compare(before)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private teams client configuration recovery journal unavailable")
	}
	handlers := RecoveryHandlers(sdk)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("teams client configuration restoration unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("teams client configuration journal close failed")
		}
	})
	snapshot, err := json.Marshal(map[string]bool{"value": *before.AllowOrganizationTab})
	if err != nil {
		t.Fatal("teams client configuration original could not be journaled")
	}
	entry, err := journal.PlanRestore("client-configuration", "Global", snapshot)
	if err != nil {
		t.Fatal("teams client configuration restore intent not journaled")
	}
	want := false
	_, response, err = s.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{AllowOrganizationTab: policy.Set(want)}})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("teams client configuration update failed; restoration intent retained")
	}
	if err := journal.Applied(entry, "Global"); err != nil {
		t.Fatal("teams client configuration update receipt not journaled")
	}
	expected := clientConfigurationUpdateProjection(before)
	expected["AllowOrganizationTab"] = &want
	var updated *resource.Configuration
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := s.GetByIdentity(ctx, "Global")
		matched := err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && labkit.SameProjection(expected, clientConfigurationUpdateProjection(v))
		if matched {
			updated = v
		}
		return matched, err
	}); err != nil {
		t.Fatal("teams client configuration update and omitted settings did not persist")
	}
	t.Log("configuration update/read-back and omission: passed")
	compare(updated)
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("teams client configuration original restoration failed")
	}
	restored, _, err := s.GetByIdentity(ctx, "Global")
	if err != nil || restored == nil || restored.Identity == nil || *restored.Identity != "Global" || !labkit.SameProjection(clientConfigurationUpdateProjection(before), clientConfigurationUpdateProjection(restored)) {
		t.Fatal("teams client configuration original state not independently restored")
	}
	compare(restored)
	t.Log("configuration restoration/read-back: passed")
}

package onlinevoicemailvalidationconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/online_voicemail_validation_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func voicemailValidationProjection(v *resource.Configuration) map[string]any {
	return map[string]any{"AudioFileValidationEnabled": v.AudioFileValidationEnabled, "AudioFileValidationUri": v.AudioFileValidationURI}
}

// TestAccVoicemailValidationUpdateRestore requires explicit consequential opt-in
// and pinned comparisons before loading credentials or changing the setting.
// Only the Boolean setting is changed; the returned URI is never fetched.
func TestAccVoicemailValidationUpdateRestore(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid voicemail validation mutation configuration")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("voicemail validation update requires explicit consequential mutation opt-in")
	} else if err != nil {
		t.Fatal("invalid voicemail validation mutation enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("configuration update requires pinned read comparisons before mutation")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	s := sdk.TeamsAdminAPI.OnlineVoicemailValidationConfigurations
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	before, response, err := s.GetByIdentity(ctx, "Global")
	if err != nil || before == nil || before.Identity == nil || *before.Identity != "Global" || before.AudioFileValidationEnabled == nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("readable non-null original voicemail validation setting required; mutation refused")
	}
	compare := func(v *resource.Configuration) {
		tenant, _, ok := strings.Cut(binding, "|")
		if !ok || !labkit.SameProjection(voicemailValidationProjection(v), voicemailValidationOracle(t, ctx, tenant).Settings) {
			t.Fatal("Go and PowerShell voicemail validation getters differ")
		}
		t.Log("PowerShell 8.1.0 / Go configuration read parity: passed")
	}
	compare(before)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private voicemail validation recovery journal unavailable")
	}
	handlers := RecoveryHandlers(sdk)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("voicemail validation restoration unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("voicemail validation journal close failed")
		}
	})
	snapshot, err := json.Marshal(map[string]bool{"value": *before.AudioFileValidationEnabled})
	if err != nil {
		t.Fatal("voicemail validation original could not be journaled")
	}
	entry, err := journal.PlanRestore("voicemail-validation-config", "Global", snapshot)
	if err != nil {
		t.Fatal("voicemail validation restore intent not journaled")
	}
	want := !*before.AudioFileValidationEnabled
	_, response, err = s.PatchByIdentity(ctx, "Global", resource.PatchRequest{Settings: resource.Settings{AudioFileValidationEnabled: policy.Set(want)}})
	if err != nil {
		logVoicemailWriteFailure(t, response)
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("voicemail validation update failed; restoration intent retained")
	}
	if err := journal.Applied(entry, "Global"); err != nil {
		t.Fatal("voicemail validation update receipt not journaled")
	}
	expected := voicemailValidationProjection(before)
	expected["AudioFileValidationEnabled"] = &want
	var updated *resource.Configuration
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := s.GetByIdentity(ctx, "Global")
		matched := err == nil && v != nil && v.Identity != nil && *v.Identity == "Global" && labkit.SameProjection(expected, voicemailValidationProjection(v))
		if matched {
			updated = v
		}
		return matched, err
	}); err != nil {
		t.Fatal("voicemail validation update and omitted settings did not persist")
	}
	t.Log("configuration update/read-back and omission: passed")
	compare(updated)
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("voicemail validation original restoration failed")
	}
	restored, _, err := s.GetByIdentity(ctx, "Global")
	if err != nil || restored == nil || restored.Identity == nil || *restored.Identity != "Global" || !labkit.SameProjection(voicemailValidationProjection(before), voicemailValidationProjection(restored)) {
		t.Fatal("voicemail validation original state not independently restored")
	}
	compare(restored)
	t.Log("configuration restoration/read-back: passed")
}

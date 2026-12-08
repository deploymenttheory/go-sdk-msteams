package applicationmeetingconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/application_meeting_configuration"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// This scenario touches only an originally empty list and the bound lab app.
func TestAccApplicationMeetingConfigurationUpdateRestore(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid application meeting mutation configuration")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("application meeting update requires explicit consequential mutation opt-in")
	} else if err != nil {
		t.Fatal("invalid application meeting mutation enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("application meeting update requires pinned read comparisons")
	}
	sdk, binding, appID := labkit.SDKClient(t)
	if !labkit.DirectoryID.MatchString(appID) {
		t.Fatal("bound lab application GUID required")
	}
	s := sdk.TeamsAdminAPI.ApplicationMeetingConfigurations
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	before, response, err := s.GetById(ctx, "Global")
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("readable original application meeting setting required; update refused")
	}
	ids, err := applicationMeetingIDs(before)
	if err != nil || len(ids) != 0 {
		t.Fatal("application meeting scenario requires an explicitly empty original allow-list")
	}
	compare := func(want []string) {
		actual := applicationMeetingOracle(t, ctx)
		if actual.AppIDs == nil || len(actual.AppIDs) != len(want) {
			t.Fatal("Go and PowerShell application meeting list presence or length differs")
		}
		for i := range want {
			if !strings.EqualFold(actual.AppIDs[i], want[i]) {
				t.Fatal("Go and PowerShell application meeting app identities differ")
			}
		}
		t.Log("PowerShell 8.1.0 / Go configuration read parity: passed")
	}
	compare(ids)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private application meeting recovery journal unavailable")
	}
	handlers := RecoveryHandlers(sdk)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, handlers); err != nil {
			t.Error("application meeting restoration unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("application meeting journal close failed")
		}
	})
	empty := true
	snapshot, err := json.Marshal(applicationMeetingSnapshot{AppID: appID, EmptyOriginal: &empty})
	if err != nil {
		t.Fatal("application meeting original could not be journaled")
	}
	entry, err := journal.PlanRestore("application-meeting-config", "Global", snapshot)
	if err != nil {
		t.Fatal("application meeting restoration intent not journaled")
	}
	response, err = s.UpdateById(ctx, "Global", resource.UpdateRequest{AppIDs: policy.Strings(appID)})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("application meeting update failed; recovery intent retained")
	}
	if err := journal.Applied(entry, "Global"); err != nil {
		t.Fatal("application meeting receipt not journaled")
	}
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, _, err := s.GetById(ctx, "Global")
		if err != nil {
			return false, err
		}
		ids, err := applicationMeetingIDs(v)
		return err == nil && len(ids) == 1 && strings.EqualFold(ids[0], appID), err
	}); err != nil {
		t.Fatal("application meeting owned app update did not persist")
	}
	t.Log("configuration update/read-back and omission: passed")
	compare([]string{appID})
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("application meeting original restoration failed")
	}
	restored, _, err := s.GetById(ctx, "Global")
	if err != nil {
		t.Fatal("application meeting restoration read failed")
	}
	ids, err = applicationMeetingIDs(restored)
	if err != nil || len(ids) != 0 {
		t.Fatal("application meeting original was not independently restored")
	}
	compare(ids)
	t.Log("configuration restoration/read-back: passed")
}

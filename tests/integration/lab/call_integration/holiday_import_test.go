package callintegration

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	aa "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
	sched "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/schedules"
	aaacc "github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/auto_attendants"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func compareImportedHoliday(t *testing.T, ctx context.Context, mode, name, id, scheduleName, scheduleID, flowID string) {
	t.Helper()
	command := labkit.OracleCommand(ctx, "read-holiday-import.ps1")
	command.WaitDelay = time.Second
	command.Env = []string{}
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "TMP", "TEMP", "LANG", "DOTNET_ROOT", "SystemRoot", "WINDIR", "PSModuleAnalysisCachePath", "MSTEAMS_LAB_IDENTITY_FILE", "MSTEAMS_LAB_MODULE_PATH", "MSTEAMS_LAB_AUTH_METHOD"} {
		if value, ok := os.LookupEnv(key); ok {
			command.Env = append(command.Env, key+"="+value)
		}
	}
	command.Env = append(command.Env, "MSTEAMS_LAB_READ_ONLY=1", "MSTEAMS_LAB_POWERSHELL_ORACLE=1", "MSTEAMS_LAB_HOLIDAY_IMPORT_MODE="+mode,
		"MSTEAMS_LAB_AUTO_ATTENDANT_FIXTURE="+name, "MSTEAMS_LAB_AUTO_ATTENDANT_ID="+id,
		"MSTEAMS_LAB_SCHEDULE_FIXTURE="+scheduleName, "MSTEAMS_LAB_SCHEDULE_ID="+scheduleID)
	var output labkit.OracleBuffer
	defer func() { clear(output.Data) }()
	command.Stdout, command.Stderr = &output, io.Discard
	if command.Run() != nil || output.Exceeded {
		t.Fatal("pinned holiday import read failed; no output retained")
	}
	var observed struct {
		Success          bool   `json:"success"`
		AttendantID      string `json:"attendant_id"`
		AttendantName    string `json:"attendant_name"`
		HolidayCount     *int   `json:"holiday_count"`
		FlowCount        *int   `json:"flow_count"`
		AssociationCount *int   `json:"association_count"`
		ApplicationCount *int   `json:"application_count"`
		ScheduleID       string `json:"schedule_id"`
		ScheduleName     string `json:"schedule_name"`
		FlowID           string `json:"flow_id"`
		Start            string `json:"start"`
		End              string `json:"end"`
		GreetingCount    *int   `json:"greeting_count"`
		Action           string `json:"action"`
		Dtmf             string `json:"dtmf"`
	}
	if json.Unmarshal(output.Data, &observed) != nil || !observed.Success || observed.AttendantID != id || observed.AttendantName != name || observed.ApplicationCount == nil || *observed.ApplicationCount != 0 || observed.HolidayCount == nil || observed.FlowCount == nil || observed.AssociationCount == nil {
		t.Fatal("PowerShell and Go owned holiday attendant differ")
	}
	if mode == "baseline" {
		if *observed.HolidayCount != 0 || *observed.FlowCount != 0 || *observed.AssociationCount != 0 {
			t.Fatal("PowerShell holiday import baseline was not empty")
		}
	} else if *observed.HolidayCount != 1 || *observed.FlowCount != 1 || *observed.AssociationCount != 1 || observed.ScheduleID != scheduleID || observed.ScheduleName != scheduleName || observed.FlowID != flowID || observed.Start != importStart || observed.End != importEnd || observed.GreetingCount == nil || *observed.GreetingCount != 0 || observed.Action != aa.ActionDisconnectCall || observed.Dtmf != aa.DtmfAutomatic {
		t.Fatal("PowerShell and Go imported holiday observations differ")
	}
	t.Log("PowerShell 8.1.0 / Go holiday import parity: passed")
}

func importedFlow(value *aa.AutoAttendant, name string) (scheduleID, flowID string, ok bool) {
	if value == nil || len(value.CallFlows) != 1 || len(value.CallHandlingAssociations) != 1 || len(value.ApplicationInstances) != 0 {
		return "", "", false
	}
	flow, link := value.CallFlows[0], value.CallHandlingAssociations[0]
	if flow.Name == nil || *flow.Name != name || flow.ID == nil || !labkit.DirectoryID.MatchString(*flow.ID) || len(flow.Greetings) != 0 || flow.Menu == nil || len(flow.Menu.Prompts) != 0 || len(flow.Menu.MenuOptions) != 1 || link.Type == nil || *link.Type != aa.AssociationHoliday || link.Enabled == nil || !*link.Enabled || link.ScheduleID == nil || !labkit.DirectoryID.MatchString(*link.ScheduleID) || link.CallFlowID == nil || *link.CallFlowID != *flow.ID {
		return "", "", false
	}
	option := flow.Menu.MenuOptions[0]
	if option.Action == nil || *option.Action != aa.ActionDisconnectCall || option.DtmfResponse == nil || *option.DtmfResponse != aa.DtmfAutomatic || option.CallTarget != nil {
		return "", "", false
	}
	return *link.ScheduleID, *flow.ID, true
}

// TestAccOwnedHolidayImport imports one documented CSV row into a new,
// unassigned attendant. Both the implicit schedule and its dependent AA are
// journaled before any writes. No account, number, membership or licence changes.
func TestAccOwnedHolidayImport(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid holiday import lab configuration")
	}
	if err := cfg.Require(lab.Mutation); errors.Is(err, lab.ErrDisabled) {
		t.Skip("holiday import requires explicit mutation opt-in and private journaling")
	} else if err != nil {
		t.Fatal("invalid holiday import mutation enablement")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("holiday import requires the pinned PowerShell oracle")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private holiday import journal unavailable")
	}
	handlers := aaacc.RecoveryHandlers(sdk)
	for kind, handler := range HolidayImportRecoveryHandlers(sdk) {
		handlers[kind] = handler
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(cleanupCtx, handlers); err != nil {
			t.Error("holiday import cleanup unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("holiday import journal close failed")
		}
	})
	name, err := journal.FixtureName("attendant")
	if err != nil {
		t.Fatal("holiday attendant fixture unavailable")
	}
	scheduleName, err := journal.FixtureName("import-fixed")
	if err != nil {
		t.Fatal("holiday schedule fixture unavailable")
	}
	scheduleEntry, err := journal.PlanCreate(importScheduleKind, scheduleName)
	if err != nil {
		t.Fatal("implicit holiday schedule was not journaled")
	}
	attendantEntry, err := journal.PlanCreateWithDependencies("auto-attendant", name, scheduleEntry)
	if err != nil {
		t.Fatal("holiday attendant dependency was not journaled")
	}
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	defaultFlow := aa.CallFlow{ID: ptr(guid(t)), Name: ptr("Default"),
		Greetings: []aa.Prompt{{ActiveType: ptr(aa.PromptTextToSpeech), TextToSpeechPrompt: ptr("SDK owned holiday import")}},
		Menu:      &aa.Menu{Name: ptr("Default menu"), MenuOptions: []aa.MenuOption{{Action: ptr(aa.ActionDisconnectCall), DtmfResponse: ptr(aa.DtmfAutomatic)}}}}
	attendant, _, err := sdk.TeamsAdminAPI.AutoAttendants.Create(ctx, aa.Settings{Name: &name, LanguageID: ptr("en-US"), TimeZoneID: ptr("UTC"), DefaultCallFlow: &defaultFlow})
	if err != nil || attendant == nil || attendant.ID == nil || attendant.Name == nil || *attendant.Name != name || !labkit.DirectoryID.MatchString(*attendant.ID) {
		t.Fatal("owned holiday attendant create failed; journal retained")
	}
	id := *attendant.ID
	if err := journal.Applied(attendantEntry, id); err != nil {
		t.Fatal("holiday attendant identity was not journaled")
	}
	baseline, _, err := sdk.TeamsAdminAPI.AutoAttendants.GetByID(ctx, id)
	if err != nil || baseline == nil || baseline.ID == nil || *baseline.ID != id || baseline.Name == nil || *baseline.Name != name || baseline.DefaultCallFlow == nil || baseline.DefaultCallFlow.ID == nil || *baseline.DefaultCallFlow.ID != *defaultFlow.ID || len(baseline.CallFlows) != 0 || len(baseline.CallHandlingAssociations) != 0 || len(baseline.ApplicationInstances) != 0 {
		t.Fatal("owned holiday attendant baseline was not empty")
	}
	holidays, _, err := sdk.TeamsAdminAPI.Schedules.ListHolidays(ctx, id, nil)
	if err != nil || holidays == nil || len(holidays) != 0 {
		t.Fatal("owned attendant holiday baseline was not empty")
	}
	cleanup := holidayImportCleanup{sdk.TeamsAdminAPI.AutoAttendants, sdk.TeamsAdminAPI.Schedules}
	if existing, err := cleanup.completeScheduleMatch(ctx, scheduleName); err != nil || existing != nil {
		t.Fatal("holiday import schedule name was not independently absent")
	}
	compareImportedHoliday(t, ctx, "baseline", name, id, scheduleName, "", "")
	t.Log("holiday import owned empty baseline: passed")
	content := holidayCSV(scheduleName)
	defer clear(content)
	result, response, importErr := sdk.TeamsAdminAPI.Schedules.ImportHolidays(ctx, id, content)
	// Reconcile once before inspecting unqualified row/flow representations.
	// A verified ID must survive later assertion failure or AA-delete cascade;
	// acquiring it does not turn an errored/partially failed import into success.
	var tracked *sched.Schedule
	readSchedule := func(readCtx context.Context) (bool, error) {
		listed, err := cleanup.completeScheduleMatch(readCtx, scheduleName)
		if err != nil {
			return false, err
		}
		if listed == nil {
			return false, nil
		}
		if !ownedImportedSchedule(listed, scheduleName) {
			return false, lab.ErrUnresolved
		}
		value, _, err := sdk.TeamsAdminAPI.Schedules.GetByID(readCtx, *listed.ID)
		if labkit.IsHTTP(err, 404) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !ownedImportedSchedule(value, scheduleName) || *value.ID != *listed.ID {
			return false, lab.ErrUnresolved
		}
		if err := journal.Applied(scheduleEntry, *value.ID); err != nil {
			return false, err
		}
		tracked = value
		return true, nil
	}
	ready, trackingErr := false, ctx.Err()
	if trackingErr == nil {
		ready, trackingErr = readSchedule(ctx)
	}
	// Poll only complete no-match/typed404 after explicit successful ACK.
	// Lost, canceled, failed or unknown-row imports get no polling delay.
	if !ready && trackingErr == nil && importErr == nil && response != nil && response.StatusCode() == 200 && importSucceeded(result, scheduleName) {
		trackingErr = labkit.ObserveUntil(ctx, readSchedule)
	}
	if importErr != nil || response == nil || response.StatusCode() != 200 || !importSucceeded(result, scheduleName) {
		labkit.LogAccessResponse(t, response, importErr)
		t.Fatal("holiday import did not explicitly succeed; journal retained")
	}
	t.Log("holiday import per-row success: passed")
	if trackingErr != nil || tracked == nil {
		t.Fatal("imported holiday schedule tracking unavailable; journal retained")
	}
	scheduleID := *tracked.ID
	value, _, err := sdk.TeamsAdminAPI.AutoAttendants.GetByID(ctx, id)
	if err != nil || value == nil || value.ID == nil || *value.ID != id || value.Name == nil || *value.Name != name || value.DefaultCallFlow == nil || value.DefaultCallFlow.ID == nil || *value.DefaultCallFlow.ID != *defaultFlow.ID {
		t.Fatal("imported holiday attendant identity differs")
	}
	linkedScheduleID, flowID, ok := importedFlow(value, scheduleName)
	if !ok || linkedScheduleID != scheduleID || flowID == *defaultFlow.ID {
		t.Fatal("imported holiday association or disconnect flow differs")
	}
	schedule, _, err := sdk.TeamsAdminAPI.Schedules.GetByID(ctx, scheduleID)
	if err != nil || !ownedImportedSchedule(schedule, scheduleName) || *schedule.ID != scheduleID || len(schedule.AssociatedConfigurationIDs) != 1 || schedule.AssociatedConfigurationIDs[0] != id {
		t.Fatal("imported holiday schedule ownership differs")
	}
	if listed, err := cleanup.completeScheduleMatch(ctx, scheduleName); err != nil || !ownedImportedSchedule(listed, scheduleName) || *listed.ID != scheduleID {
		t.Fatal("imported holiday schedule list was incomplete or inconsistent")
	}
	holidays, _, err = sdk.TeamsAdminAPI.Schedules.ListHolidays(ctx, id, &sched.HolidayOptions{Years: []string{"2028"}})
	if err != nil || len(holidays) != 1 || holidays[0] == nil || holidays[0].Name == nil || *holidays[0].Name != scheduleName || holidays[0].Year == nil || *holidays[0].Year != 2028 || !importedRange(holidays[0].DateTimeRanges) {
		t.Fatal("imported holiday visualization differs")
	}
	var flow aa.CallFlow
	if json.Unmarshal(holidays[0].CallFlow, &flow) != nil || flow.ID == nil || *flow.ID != flowID {
		t.Fatal("imported holiday visualization flow identity differs")
	}
	compareImportedHoliday(t, ctx, "imported", name, id, scheduleName, scheduleID, flowID)
	t.Log("holiday import persisted schedule and disconnect flow: passed")
	exported, _, err := sdk.TeamsAdminAPI.Schedules.GetHolidaysContent(ctx, id)
	defer clear(exported)
	if err != nil || !exportedHolidayMatches(exported, scheduleName) {
		t.Fatal("imported holiday semantic export differs")
	}
	t.Log("holiday import semantic export: passed")
	results, err := journal.Recover(ctx, handlers)
	if err != nil || len(results) != 2 {
		t.Fatal("holiday import dependency cleanup failed")
	}
	for _, result := range results {
		if result.Outcome != "cleaned" {
			t.Fatal("holiday import cleanup unresolved")
		}
	}
	t.Log("holiday import independent dependency cleanup: passed")
}

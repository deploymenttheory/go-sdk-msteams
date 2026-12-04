package callintegration

import (
	"context"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	aa "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
)

var errAssociationDraft = errors.New("association draft changed owned schedule or flow binding")

// Both association types must cross the evidenced server draft boundary. The
// public module wrapper uses the normalized reply, including provider Priority;
// locally constructing the Holiday member bypasses that normalization. Refuse
// provider replies that change an owned schedule/flow binding before submitting
// an attendant referring to those replies.
func draftAssociations(ctx context.Context, service *aa.Service, weeklyID, fixedID, flowID, holidayFlowID string) ([]aa.CallHandlingAssociation, error) {
	values := []aa.CallHandlingAssociation{}
	for _, request := range []aa.CallHandlingAssociation{
		{Type: ptr(aa.AssociationAfterHours), ScheduleID: &weeklyID, CallFlowID: &flowID},
		{Type: ptr(aa.AssociationHoliday), ScheduleID: &fixedID, CallFlowID: &holidayFlowID},
	} {
		value, _, err := service.DraftCallHandlingAssociation(ctx, request)
		if err != nil {
			return values, err
		}
		if value == nil || value.Type == nil || *value.Type != *request.Type || value.ScheduleID == nil || *value.ScheduleID != *request.ScheduleID || value.CallFlowID == nil || *value.CallFlowID != *request.CallFlowID || value.Enabled == nil || !*value.Enabled {
			return values, errAssociationDraft
		}
		values = append(values, *value)
	}
	return values, nil
}

func TestUnitAssociationDraftRefusesChangedOwnedBindings(t *testing.T) {
	t.Parallel()
	const fixedID = "00000000-0000-4000-8000-000000000004"
	const holidayFlowID = "00000000-0000-4000-8000-000000000005"
	request := `{"Type":"AfterHours","ScheduleId":"` + scheduleID + `","CallFlowId":"` + flowID + `","Enabled":true}`
	for _, reply := range []string{
		`{"Type":"Holiday","ScheduleId":"` + scheduleID + `","CallFlowId":"` + flowID + `","Enabled":true}`,
		`{"Type":"AfterHours","ScheduleId":"` + fixedID + `","CallFlowId":"` + flowID + `","Enabled":true}`,
		`{"Type":"AfterHours","ScheduleId":"` + scheduleID + `","CallFlowId":"` + holidayFlowID + `","Enabled":true}`,
		`{"Type":"AfterHours","ScheduleId":"` + scheduleID + `","CallFlowId":"` + flowID + `","Enabled":false}`,
		`{"Type":"AfterHours","ScheduleId":"` + scheduleID + `","Enabled":true}`,
	} {
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "changed-association-binding", Steps: []testutil.Exchange{
			discovery(t),
			exchange("POST", "/Teams.VoiceApps/auto-attendants/call-handling-associations/draft", "New-CsAutoAttendantCallHandlingAssociation", request, 200, `{"CallHandlingAssociation":`+reply+`}`),
		}, Want: testutil.Expected{Error: errAssociationDraft}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			values, err := draftAssociations(ctx, sdk.TeamsAdminAPI.AutoAttendants, scheduleID, fixedID, flowID, holidayFlowID)
			if len(values) != 0 {
				t.Fatal("unverified association escaped into the composition")
			}
			return testutil.Observation{Err: err}
		}})
		if err != nil || !result.Passed() {
			t.Fatalf("changed association did not stop draft composition: %v %+v", err, result.Differences())
		}
	}
}

func TestUnitBothAssociationsPreserveServerDraftPriority(t *testing.T) {
	t.Parallel()
	const fixedID = "00000000-0000-4000-8000-000000000004"
	const holidayFlowID = "00000000-0000-4000-8000-000000000005"
	after := `{"Type":"AfterHours","ScheduleId":"` + scheduleID + `","CallFlowId":"` + flowID + `","Enabled":true}`
	holiday := `{"Type":"Holiday","ScheduleId":"` + fixedID + `","CallFlowId":"` + holidayFlowID + `","Enabled":true}`
	// Priorities here are synthetic normalized DTO fields, not a claim about the
	// provider's holiday ordering rules; the caller must preserve either value.
	run(t, "server-normalized-associations", []testutil.Exchange{
		exchange("POST", "/Teams.VoiceApps/auto-attendants/call-handling-associations/draft", "New-CsAutoAttendantCallHandlingAssociation", after, 200, `{"CallHandlingAssociation":{"Type":"AfterHours","ScheduleId":"`+scheduleID+`","CallFlowId":"`+flowID+`","Enabled":true,"Priority":1}}`),
		exchange("POST", "/Teams.VoiceApps/auto-attendants/call-handling-associations/draft", "New-CsAutoAttendantCallHandlingAssociation", holiday, 200, `{"CallHandlingAssociation":{"Type":"Holiday","ScheduleId":"`+fixedID+`","CallFlowId":"`+holidayFlowID+`","Enabled":true,"Priority":0}}`),
	}, func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		values, err := draftAssociations(ctx, sdk.TeamsAdminAPI.AutoAttendants, scheduleID, fixedID, flowID, holidayFlowID)
		if err == nil && (len(values) != 2 || values[0].Priority == nil || *values[0].Priority != 1 || values[1].Priority == nil || *values[1].Priority != 0 || values[0].CallFlowID == nil || *values[0].CallFlowID != flowID || values[1].CallFlowID == nil || *values[1].CallFlowID != holidayFlowID) {
			t.Fatal("composition dropped provider-normalized association priorities")
		}
		return testutil.Observation{Err: err}
	})
}

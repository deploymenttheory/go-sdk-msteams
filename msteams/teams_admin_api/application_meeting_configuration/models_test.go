package applicationmeetingconfiguration_test

import (
	"encoding/json"
	"reflect"
	"testing"

	configuration "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/application_meeting_configuration"
)

func TestUnitSnapshotRetainsNullOmissionEmptyAndFutureFields(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{`{"Identity":"Global"}`, `{"Identity":"Global","AllowRemoveParticipantAppIds":null}`, `{"Identity":"Global","AllowRemoveParticipantAppIds":[]}`, `{"Identity":"Global","AllowRemoveParticipantAppIds":["a",""]}`, `{"Identity":"Global","AllowRemoveParticipantAppIds":[{"Future":false}],"Future":{"value":null}}`} {
		var value configuration.Configuration
		if json.Unmarshal([]byte(raw), &value) != nil {
			t.Fatal("valid response rejected")
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var actual, want map[string]json.RawMessage
		if json.Unmarshal(encoded, &actual) != nil || json.Unmarshal([]byte(raw), &want) != nil || !reflect.DeepEqual(actual, want) {
			t.Fatal("snapshot changed received values")
		}
	}
}

package teamsremotelogcollectiondevice_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_remote_log_collection_device"
)

func TestUnitDirectCreateGetDeleteSequence(t *testing.T) {
	const id = "Global/00000000-0000-4000-8000-000000000001"
	const endpoint = "https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/TeamsRemoteLogCollectionDevice"
	const reply = `{"Identity":"Global/00000000-0000-4000-8000-000000000001","Future":{"enabled":false}}`
	step := func(method, path, command, body string, status int, reply string) testutil.Exchange {
		headers := http.Header{"MPACmdlet": {"true"}, "X-MS-CmdletName": {command}, "X-MS-Target-Uri": nil}
		var raw json.RawMessage
		if body != "" {
			raw = json.RawMessage(body)
			headers.Set("Content-Type", "application/json; charset=utf-8")
		}
		return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: endpoint + path, Audience: auth.TeamsAdminAudience, Headers: headers, JSON: raw}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: []byte(reply)}}
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "explicit-crud", Steps: []testutil.Exchange{
		step("POST", "", "New-CsTeamsRemoteLogCollectionDevice", `{"Identity":"Global/00000000-0000-4000-8000-000000000001","DeviceId":"00000000-0000-4000-8000-000000000002","UserId":"00000000-0000-4000-8000-000000000003","ExpireAfter":"2030-01-01T00:00:00Z"}`, 201, reply),
		step("GET", "/configuration/"+id, "Get-CsTeamsRemoteLogCollectionDevice", "", 200, reply),
		step("DELETE", "/configuration/"+id, "Remove-CsTeamsRemoteLogCollectionDevice", `{"Identity":"Global/00000000-0000-4000-8000-000000000001"}`, 204, ""),
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		service := sdk.TeamsAdminAPI.TeamsRemoteLogCollectionDevices
		created, response, err := service.Create(ctx, id, resource.CreateRequest{Settings: resource.Settings{DeviceID: policy.Set("00000000-0000-4000-8000-000000000002"), UserID: policy.Set("00000000-0000-4000-8000-000000000003"), ExpireAfter: policy.Set("2030-01-01T00:00:00Z")}})
		if err != nil || response == nil || response.StatusCode() != 201 || created == nil || string(created.RawFields["Future"]) != `{"enabled":false}` {
			t.Fatal("create lost direct resource or receipt")
		}
		read, response, err := service.GetById(ctx, id)
		if err != nil || read == nil || response == nil || *read.Identity != id {
			t.Fatal("explicit get failed")
		}
		deleted, response, err := service.DeleteById(ctx, id, policy.Controls{})
		if err != nil || deleted != nil || response == nil || response.StatusCode() != 204 {
			t.Fatal("empty delete invented resource")
		}
		return testutil.Observation{}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("direct CRUD differs: %v %+v", err, result.Differences())
	}
}

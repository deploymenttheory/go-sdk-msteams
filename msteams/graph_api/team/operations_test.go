package team_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	"github.com/go-resty/resty/v2"
)

func TestUnitCreateBindsUsersAndTemplatesToSelectedCloud(t *testing.T) {
	t.Parallel()
	for _, cloud := range []string{"commercial", "gcc", "gcch", "dod", "china", "france", "germany"} {
		for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
			t.Run(cloud+"/"+string(mode), func(t *testing.T) {
				env, err := auth.ResolveEnvironment(cloud, nil)
				if err != nil {
					t.Fatal(err)
				}
				falseValue, empty := false, ""
				want := `{"template@odata.bind":"` + env.Endpoints.Graph + `/v1.0/teamsTemplates('standard')","displayName":"fixture","description":"","memberSettings":{"allowDeleteChannels":false},"members":[{"@odata.type":"#microsoft.graph.aadUserConversationMember","roles":["owner"],"user@odata.bind":"` + env.Endpoints.Graph + `/v1.0/users('` + userID + `')"}]}`
				sdk, _, calls := fixture(t, cloud, mode, exchange{method: "POST", path: "/v1.0/teams", json: want, contentType: "application/json", status: 202,
					header: http.Header{"Location": {"/teams('" + teamID + "')/operations('" + opID + "')"}}})
				members := []team.InitialMember{{UserID: userID, Owner: true}}
				accepted, response, err := sdk.GraphAPI.Teams.Create(t.Context(), team.CreateRequest{DisplayName: "fixture", Description: &empty,
					Settings: team.Settings{MemberSettings: &team.MemberSettings{AllowDeleteChannels: &falseValue}}, Members: members})
				if err != nil || accepted == nil || accepted.TeamID != teamID || response.StatusCode() != 202 || *calls != 1 {
					t.Fatal("create was not accepted once")
				}
				location, parseErr := url.Parse(accepted.Location)
				if parseErr != nil || accepted.OperationID != opID || location.Scheme+"://"+location.Host != env.Endpoints.Graph || location.Path != "/v1.0/teams('"+teamID+"')/operations('"+opID+"')" || members[0].UserID != userID {
					t.Fatal("accepted handle, cloud or caller members changed")
				}

			})
		}
	}
}

func TestUnitDelegatedCreateCanOmitMembers(t *testing.T) {
	t.Parallel()
	sdk, _, _ := fixture(t, "commercial", auth.Delegated, exchange{method: "POST", path: "/v1.0/teams", json: `{"template@odata.bind":"https://graph.microsoft.com/v1.0/teamsTemplates('educationClass')","displayName":"fixture"}`, status: 202,
		header: http.Header{"Location": {"https://graph.microsoft.com/v1.0/teams/" + teamID + "/operations/" + opID}}})
	accepted, response, err := sdk.GraphAPI.Teams.Create(t.Context(), team.CreateRequest{DisplayName: "fixture", TemplateID: "educationClass"})
	if err != nil || accepted == nil || response == nil {
		t.Fatal("delegated create unexpectedly required initial members")
	}
}

func TestUnitCreateValidationDoesNotAcquireTokens(t *testing.T) {
	t.Parallel()
	sdk, p, _ := fixture(t, "commercial", auth.Application)
	for _, value := range []team.CreateRequest{
		{}, {DisplayName: " "}, {DisplayName: "fixture"},
		{DisplayName: "fixture", TemplateID: "standard')/users('private", Members: []team.InitialMember{{UserID: userID}}},
		{DisplayName: "fixture", Members: []team.InitialMember{{UserID: "../private"}}},
	} {
		if accepted, response, err := sdk.GraphAPI.Teams.Create(t.Context(), value); !errors.Is(err, client.ErrRequest) || response != nil || accepted != nil {
			t.Fatal("invalid create sent")
		}
	}
	if p.calls != 0 {
		t.Fatal("local create validation acquired credentials")
	}
}

func TestUnitOperationReceiptRejectsUnsafeLocationsWithoutLosingResponse(t *testing.T) {
	t.Parallel()
	for i, location := range []string{
		"", "https://foreign.invalid/v1.0/teams/" + teamID + "/operations/" + opID,
		"//foreign.invalid/v1.0/teams/" + teamID + "/operations/" + opID,
		"http://graph.microsoft.com/v1.0/teams/" + teamID + "/operations/" + opID,
		"/v1.0/users/" + userID,
		"/beta/teams/" + teamID + "/operations/" + opID,
		"/v1.0/teams/" + teamID + "/operations/" + opID + "?private=1",
		"/v1.0/teams/" + teamID + "/operations/" + opID + "#private",
		"/v1.0/teams/" + teamID + "/operations/../users",
		"/v1.0/teams/" + teamID + "/operations/private%2Fsegment",
		"/v1.0/teams/" + userID + "/operations/" + opID,
	} {
		t.Run(fmt.Sprintf("case-%d", i), func(t *testing.T) {
			sdk, _, calls := fixture(t, "commercial", auth.Application, exchange{method: "POST", path: "/v1.0/teams/" + teamID + "/archive", status: 202,
				header: http.Header{"Location": {location}}})
			accepted, response, err := sdk.GraphAPI.Teams.Archive(t.Context(), teamID, team.ArchiveOptions{})
			if err == nil || accepted != nil || response == nil || response.StatusCode() != 202 || *calls != 1 {
				t.Fatal("unsafe handle followed or acceptance lost")
			}
		})
	}
}

func TestUnitArchiveAndUnarchiveWireBodies(t *testing.T) {
	t.Parallel()
	falseValue := false
	header := http.Header{"Location": {"/v1.0/teams/" + teamID + "/operations/" + opID}}
	sdk, _, calls := fixture(t, "commercial", auth.Delegated,
		exchange{method: "POST", path: "/v1.0/teams/" + teamID + "/archive", status: 202, header: header},
		exchange{method: "POST", path: "/v1.0/teams/" + teamID + "/archive", json: `{"shouldSetSpoSiteReadOnlyForMembers":false}`, status: 202, header: header},
		exchange{method: "POST", path: "/v1.0/teams/" + teamID + "/unarchive", status: 202, header: header})
	for _, options := range []team.ArchiveOptions{{}, {ShouldSetSpoSiteReadOnlyForMembers: &falseValue}} {
		accepted, response, err := sdk.GraphAPI.Teams.Archive(t.Context(), teamID, options)
		if err != nil || accepted == nil || response == nil {
			t.Fatal("archive failed")
		}
	}
	accepted, response, err := sdk.GraphAPI.Teams.Unarchive(t.Context(), teamID)
	if err != nil || accepted == nil || response == nil || *calls != 3 {
		t.Fatal("unarchive failed or unexpected implicit read/wait")
	}
}

func TestUnitArchiveSharePointOptionIsRejectedInApplicationMode(t *testing.T) {
	t.Parallel()
	sdk, p, _ := fixture(t, "commercial", auth.Application)
	for _, value := range []bool{true, false} {
		if accepted, response, err := sdk.GraphAPI.Teams.Archive(t.Context(), teamID, team.ArchiveOptions{ShouldSetSpoSiteReadOnlyForMembers: &value}); !errors.Is(err, team.ErrArchiveOption) || response != nil || accepted != nil {
			t.Fatal("application SharePoint option accepted")
		}
	}
	if p.calls != 0 {
		t.Fatal("unsupported option acquired tokens")
	}
}

func TestUnitOperationSubmissionIsNeverReplayed(t *testing.T) {
	t.Parallel()
	for _, action := range []string{"create", "archive", "unarchive"} {
		t.Run(action, func(t *testing.T) {
			path, body := "/v1.0/teams/"+teamID+"/"+action, ""
			if action == "create" {
				path = "/v1.0/teams"
				body = `{"displayName":"fixture","template@odata.bind":"https://graph.microsoft.com/v1.0/teamsTemplates('standard')"}`
			}
			sdk, _, calls := fixture(t, "commercial", auth.Delegated, exchange{method: "POST", path: path, json: body, status: 503, body: `{"error":{"code":"ServiceUnavailable"}}`})
			var accepted *team.OperationReceipt
			var response *resty.Response
			var err error
			switch action {
			case "create":
				accepted, response, err = sdk.GraphAPI.Teams.Create(t.Context(), team.CreateRequest{DisplayName: "fixture"})
			case "archive":
				accepted, response, err = sdk.GraphAPI.Teams.Archive(t.Context(), teamID, team.ArchiveOptions{})
			case "unarchive":
				accepted, response, err = sdk.GraphAPI.Teams.Unarchive(t.Context(), teamID)
			}
			var apiErr *client.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != 503 || response == nil || accepted != nil || *calls != 1 {
				t.Fatal("submission replayed or failure metadata lost")
			}
		})
	}
}

func TestUnitGetOperationReturnsServerResourceWithOneRead(t *testing.T) {
	for _, state := range []string{"notStarted", "inProgress", "succeeded", "failed", "futureStatus"} {
		t.Run(state, func(t *testing.T) {
			// Synthetic resource preserves server status, target, dates, error and future fields.
			body := `{"id":"` + opID + `","status":"` + state + `","attemptsCount":2,"operationType":"createTeam","createdDateTime":"2026-01-01T00:00:00Z","targetResourceId":"` + teamID + `","targetResourceLocation":"https://foreign.invalid/opaque","error":{"code":"Detail","message":"diagnostic"},"future":true}`
			sdk, _, calls := fixture(t, "commercial", auth.Application, exchange{method: "GET", path: "/v1.0/teams/" + teamID + "/operations/" + opID, protocolSource: "https://learn.microsoft.com/en-us/graph/api/resources/teamsasyncoperation?view=graph-rest-1.0", status: 200, body: body})
			result, response, err := sdk.GraphAPI.Teams.GetOperationById(t.Context(), teamID, opID)
			if err != nil || result == nil || response == nil || *calls != 1 {
				t.Fatalf("read: %v", err)
			}
			if result.Status == nil || string(*result.Status) != state || result.Error == nil || *result.Error.Code != "Detail" || result.CreatedDateTime == nil || *result.AttemptsCount != 2 || string(result.RawFields["future"]) != "true" {
				t.Fatal("server resource changed")
			}
		})
	}
}

func TestUnitGetOperationErrorsRetainResponse(t *testing.T) {
	for _, tc := range []struct {
		body   string
		status int
		want   error
	}{
		{`null`, 200, client.ErrDecode}, {`{"id":"different"}`, 200, client.ErrOperationState},
		{`{"id":"` + opID + `"}`, 202, team.ErrUnexpectedStatus}, {`{"error":{"code":"Denied"}}`, 403, auth.ErrForbidden},
	} {
		sdk, _, calls := fixture(t, "commercial", auth.Application, exchange{method: "GET", path: "/v1.0/teams/" + teamID + "/operations/" + opID, status: tc.status, body: tc.body})
		value, response, err := sdk.GraphAPI.Teams.GetOperationById(t.Context(), teamID, opID)
		if !errors.Is(err, tc.want) || value != nil || response == nil || *calls != 1 {
			t.Fatalf("unexpected operation read: %v", err)
		}
	}
}

func TestUnitGetOperationOpaqueIDAndLocalValidation(t *testing.T) {
	id := "opaque/id+value="
	sdk, _, calls := fixture(t, "commercial", auth.Application, exchange{method: "GET", path: "/v1.0/teams/" + teamID + "/operations/" + url.PathEscape(id), protocolSource: "https://learn.microsoft.com/en-us/graph/api/resources/teamsasyncoperation?view=graph-rest-1.0", status: 200, body: `{"id":"` + id + `","status":"inProgress"}`})
	value, _, err := sdk.GraphAPI.Teams.GetOperationById(t.Context(), teamID, id)
	if err != nil || value.ID != id || *calls != 1 {
		t.Fatalf("opaque ID: %v", err)
	}
	invalid, provider, _ := fixture(t, "commercial", auth.Application)
	for _, bad := range []string{"", " ", ".", "..", "bad\\id", "bad\nid"} {
		if _, _, err := invalid.GraphAPI.Teams.GetOperationById(t.Context(), teamID, bad); !errors.Is(err, client.ErrRequest) {
			t.Fatalf("invalid ID: %v", err)
		}
	}
	if provider.calls != 0 {
		t.Fatal("invalid ID acquired token")
	}
}

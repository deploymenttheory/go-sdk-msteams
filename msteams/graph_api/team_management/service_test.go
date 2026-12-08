package teammanagement_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	management "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_management"
)

const groupID = "00000000-0000-4000-8000-000000000002"
const ownerID = "00000000-0000-4000-8000-000000000001"
const groupBody = `{"id":"` + groupID + `","displayName":"Group name","description":"Group description","mailNickname":"fixture","visibility":"Private","futureGroup":false}`
const teamBody = `{"id":"` + groupID + `","displayName":"Team name","isArchived":false,"internalId":"native-internal","futureTeam":null}`
const settingsBody = `{"memberSettings":{},"guestSettings":{},"messagingSettings":{},"funSettings":{},"discoverySettings":{}}`

func creationRequest() management.CreateRequest {
	alias := "fixture"
	return management.CreateRequest{DisplayName: "Fixture", MailNickname: &alias, Owner: ownerID}
}
func runCase(t *testing.T, c testutil.Case) {
	t.Helper()
	if c.Mode == "" {
		c.Mode = auth.Delegated
	}
	result, err := testutil.Run(t.Context(), c)
	if err != nil || !result.Passed() {
		t.Fatalf("management request sequence differed: %v %+v", err, result.Differences())
	}
}
func protocol(method, path, body string, status int, reply string) testutil.Exchange {
	headers := http.Header{"Accept": {"application/json"}}
	var raw json.RawMessage
	if body != "" {
		raw = json.RawMessage(body)
		headers.Set("Content-Type", "application/json")
	}
	return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: auth.GraphAudience + path, Audience: auth.GraphAudience, Headers: headers, JSON: raw}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: []byte(reply)}}
}
func reads() []testutil.Exchange {
	return []testutil.Exchange{protocol("GET", "/v1.0/groups/"+groupID, "", 200, groupBody), protocol("GET", "/v1.0/teams/"+groupID, "", 200, teamBody)}
}
func checkManaged(t *testing.T, value *management.ManagedTeam) {
	t.Helper()
	if value == nil || value.Group == nil || value.Team == nil || value.Group.ID != groupID || value.Team.ID != groupID || string(value.Group.RawFields["futureGroup"]) != "false" || string(value.Team.RawFields["futureTeam"]) != "null" {
		t.Fatal("actual group/team resources were lost")
	}
}

func TestUnitManagementReadsRetainPartialResources(t *testing.T) {
	t.Parallel()
	for _, denied := range []bool{false, true} {
		steps := reads()
		var want error
		if denied {
			steps[1].Reply.Status = 403
			steps[1].Reply.Body = []byte(`{"error":{"code":"Forbidden"}}`)
			want = auth.ErrForbidden
		}
		runCase(t, testutil.Case{Name: "paired-read", Steps: steps, Want: testutil.Expected{Error: want, Status: steps[1].Reply.Status}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			value, response, err := sdk.GraphAPI.TeamManagement.GetById(ctx, groupID)
			if denied {
				if value == nil || value.Group == nil || value.Team != nil {
					t.Fatal("failed second read discarded first resource")
				}
			} else {
				checkManaged(t, value)
			}
			return testutil.Observation{Response: response, Err: err}
		}})
	}
}

func TestUnitManagementUpdateOrdersWritesAndExplicitReadback(t *testing.T) {
	t.Parallel()
	for _, denied := range []bool{false, true} {
		steps := []testutil.Exchange{protocol("PATCH", "/v1.0/groups/"+groupID, `{"description":""}`, 204, ""), protocol("PATCH", "/v1.0/teams/"+groupID, settingsBody, 204, "")}
		var want error
		status := 200
		if denied {
			steps[1].Reply.Status = 403
			want = auth.ErrForbidden
			status = 403
		} else {
			steps = append(steps, reads()...)
		}
		runCase(t, testutil.Case{Name: "ordered-update", Steps: steps, Want: testutil.Expected{Error: want, Status: status}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			empty := ""
			value, response, err := sdk.GraphAPI.TeamManagement.UpdateById(ctx, groupID, management.UpdateRequest{Properties: group.UpdateRequest{Description: &empty}})
			if !denied {
				checkManaged(t, value)
			}
			return testutil.Observation{Response: response, Err: err}
		}})
	}
}

func TestUnitManagementCreationAndMigrationNeverPollOrCompensate(t *testing.T) {
	t.Parallel()
	request := `{"displayName":"Fixture","mailNickname":"fixture","groupTypes":["Unified"],"mailEnabled":true,"securityEnabled":false,"visibility":"Private","creationOptions":["ExchangeProvisioningFlags:3552"],"owners@odata.bind":["` + auth.GraphAudience + `/v1.0/users/` + ownerID + `"],"members@odata.bind":["` + auth.GraphAudience + `/v1.0/users/` + ownerID + `"]}`
	for _, owned := range []bool{false, true} {
		for _, status := range []int{201, 403, 404, 503} {
			first := protocol("GET", "/v1.0/groups/"+groupID, "", 200, groupBody)
			if owned {
				first = protocol("POST", "/v1.0/groups", request, 201, groupBody)
			}
			reply := teamBody
			var api *client.APIError
			if status != 201 {
				reply = `{"error":{"code":"FixtureDenied"}}`
				api = &client.APIError{Backend: client.Graph, StatusCode: status, Codes: []string{"FixtureDenied"}}
			}
			runCase(t, testutil.Case{Name: "create-or-migrate", Steps: []testutil.Exchange{first, protocol("PUT", "/v1.0/groups/"+groupID+"/team", settingsBody, status, reply)}, Want: testutil.Expected{Status: status, APIError: api}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				if owned {
					value, response, err := sdk.GraphAPI.TeamManagement.Create(ctx, creationRequest())
					if status == 201 {
						checkManaged(t, value)
					} else if value == nil || value.Group == nil || value.Team != nil {
						t.Fatal("teamification error discarded the created group")
					}
					return testutil.Observation{Response: response, Err: err}
				}
				value, response, err := sdk.GraphAPI.TeamManagement.MigrateGroup(ctx, groupID)
				if status == 201 {
					checkManaged(t, value)
				} else if value == nil || value.Group == nil || value.Team != nil {
					t.Fatal("migration error discarded the supplied group")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		}
	}
}

func TestUnitManagementArchiveReturnsReceiptWithoutWaiting(t *testing.T) {
	t.Parallel()
	const operationID = "00000000-0000-4000-8000-000000000003"
	for _, archive := range []bool{true, false} {
		steps := reads()
		action := "archive"
		if !archive {
			action = "unarchive"
			steps[1].Reply.Body = []byte(`{"id":"` + groupID + `","isArchived":true}`)
		}
		submit := protocol("POST", "/v1.0/teams/"+groupID+"/"+action, "", 202, "")
		submit.Reply.Headers.Set("Location", "/teams('"+groupID+"')/operations('"+operationID+"')")
		steps = append(steps, submit)
		runCase(t, testutil.Case{Name: "archive-receipt", Steps: steps, Want: testutil.Expected{Status: 202}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			receipt, response, err := sdk.GraphAPI.TeamManagement.SetArchivedState(ctx, groupID, archive, team.ArchiveOptions{})
			if err == nil && (receipt == nil || receipt.TeamID != groupID || receipt.OperationID != operationID) {
				t.Fatal("archive receipt lost the native operation identity")
			}
			return testutil.Observation{Response: response, Err: err}
		}})
	}
}

func TestUnitManagementListAllRetainsPrefixOnHydrationFailure(t *testing.T) {
	t.Parallel()
	const secondID = "00000000-0000-4000-8000-000000000004"
	query := url.Values{"$filter": {"resourceProvisioningOptions/Any(x:x eq 'Team')"}, "$top": {"999"}, "$count": {"true"}}
	discover := protocol("GET", "/beta/groups?"+query.Encode(), "", 200, `{"value":[{"id":"`+groupID+`"},{"id":"`+secondID+`"}]}`)
	discover.Request.Headers.Set("ConsistencyLevel", "eventual")
	steps := append([]testutil.Exchange{discover}, reads()...)
	steps = append(steps, protocol("GET", "/v1.0/groups/"+secondID, "", 403, `{"error":{"code":"Forbidden"}}`))
	runCase(t, testutil.Case{Name: "explicit-list-all", Steps: steps, Want: testutil.Expected{Error: auth.ErrForbidden, Status: 403}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		result, err := sdk.GraphAPI.TeamManagement.ListAll(ctx, management.ListOptions{}, client.PagingOptions{MaxPages: 2, MaxItems: 10})
		if len(result.Items) != 1 {
			t.Fatal("later hydration failure discarded completed resources")
		}
		checkManaged(t, &result.Items[0])
		return testutil.Observation{Response: result.Response, Err: err}
	}})
}

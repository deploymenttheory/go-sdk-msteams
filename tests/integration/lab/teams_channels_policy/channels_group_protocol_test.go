package teamschannelspolicyacc

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	channels "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_channels_policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const channelsTestTenant = "00000000-0000-4000-8000-000000000001"
const channelsTestGroup = "00000000-0000-4000-8000-000000000020"
const channelsGroupBase = "/Skype.Policy/groupPolicyAssignments/" + channelsTestGroup + "/policyTypes"

func channelsGroupSource(t *testing.T) ([]byte, json.RawMessage) {
	t.Helper()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/group_assignment_synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Assignment json.RawMessage `json:"assignment"`
	}
	if json.Unmarshal(raw, &fixture) != nil || fixture.Assignment == nil {
		t.Fatal("invalid authored group fixture")
	}
	return discovery, fixture.Assignment
}

func TestUnitChannelsNativeGroupReceiptsAndIndependentRead(t *testing.T) {
	t.Parallel()
	discovery, assignment := channelsGroupSource(t)
	raw, err := os.ReadFile("testdata/group_assignment_synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name     string          `json:"name"`
			Status   int             `json:"status"`
			Reply    json.RawMessage `json:"reply"`
			Rank     *int32          `json:"rank"`
			Binding  bool            `json:"binding"`
			Expected json.RawMessage `json:"expected_body"`
		} `json:"cases"`
	}
	if json.Unmarshal(raw, &fixture) != nil || len(fixture.Cases) != 4 {
		t.Fatal("invalid native group cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			reply := tc.Reply
			if bytes.Equal(reply, []byte("null")) {
				reply = nil
			}
			native := labkit.CleanupExchange("POST", channelsGroupBase+"/TeamsChannelsPolicy", tc.Status, string(reply))
			native.Request.JSON = tc.Expected
			native.Request.Headers = http.Header{"Accept": {"application/json"}, "Content-Type": {"application/json"}, "X-Ms-Cmdletname": {"Grant-CsTeamsChannelsPolicy"}, "X-Ms-Target-Uri": {"https://admin.example.invalid/"}, "Mpacmdlet": nil}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.Name, Want: testutil.Expected{Status: 200}, Steps: []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), native, labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", channelsGroupBase+"/TeamsChannelsPolicy", 200, string(assignment))}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				var grant *channels.GroupAssignment
				var originalRank int32
				if tc.Rank != nil {
					originalRank = *tc.Rank
				}
				var responseObservation testutil.Observation
				if tc.Binding {
					v, r, e := sdk.TeamsAdminAPI.TeamsChannelsPolicies.Assign(ctx, channels.Assignment{Group: &channels.GroupGrant{ID: channelsTestGroup, PolicyName: "fixture-policy-a", Rank: tc.Rank}})
					grant = v
					responseObservation = testutil.Observation{Response: r, Err: e}
				} else {
					v, r, e := sdk.TeamsAdminAPI.TeamsChannelsPolicies.AssignToGroup(ctx, channelsTestGroup, "fixture-policy-a", tc.Rank)
					grant = v
					responseObservation = testutil.Observation{Response: r, Err: e}
				}
				if responseObservation.Err != nil {
					return responseObservation
				}
				if grant == nil || grant.Accepted != (tc.Status == 202) || responseObservation.Response == nil || responseObservation.Response.StatusCode() != tc.Status {
					t.Fatal("Channels generated202/204 receipt lost")
				}
				if tc.Rank != nil && *tc.Rank != originalRank {
					t.Fatal("native rank binding changed caller input")
				}
				if tc.Status == 204 {
					if grant.OperationID != "" || grant.RawJSON != nil {
						t.Fatal("empty204 invented metadata")
					}
				} else {
					var expected struct {
						ID string `json:"OperationId"`
					}
					if json.Unmarshal(reply, &expected) != nil || grant.OperationID != expected.ID || !bytes.Equal(grant.RawJSON, reply) {
						t.Fatal("opaque operation ID or raw accepted receipt changed")
					}
				}
				// Channels exposes no operation getter. Only the actual independent group
				// definition read below establishes persisted configuration.
				value, response, err := sdk.TeamsAdminAPI.PolicyAssignments.GetGroup(ctx, channelsTestGroup, "TeamsChannelsPolicy")
				if err == nil && (value == nil || value.PolicyName == nil || *value.PolicyName != "fixture-policy-a" || value.Priority == nil || *value.Priority != 1) {
					t.Fatal("native grant was mistaken for persisted configuration")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("Channels native protocol differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitChannelsBarrierReopensAndProtectsOwnedPolicies(t *testing.T) {
	file := filepath.Join(t.TempDir(), "group.json")
	binding := channelsTestTenant + "|fixture"
	if err := os.WriteFile(file, []byte(`{"tenant_id":"`+channelsTestTenant+`","group_id":"`+channelsTestGroup+`","display_name":"go-sdk-msteams acceptance policy group","mail_nickname":"go-sdk-msteams-acceptance-policy","security_enabled":true,"mail_enabled":false,"role_assignable":false,"empty_membership_verified":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE", file)
	discovery, template := channelsGroupSource(t)
	for _, scenario := range []string{"lost-empty", "owned-observed", "foreign"} {
		t.Run(scenario, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "private")
			journal, err := lab.NewJournal(directory, binding)
			if err != nil {
				t.Fatal(err)
			}
			names := []string{}
			parents := []string{}
			for _, label := range []string{"group-channels-a", "group-channels-b"} {
				name, err := journal.FixtureName(label)
				if err != nil {
					t.Fatal(err)
				}
				entry, err := journal.PlanCreate("group-channels-policy", name)
				if err != nil {
					t.Fatal(err)
				}
				if err := journal.Applied(entry, name); err != nil {
					t.Fatal(err)
				}
				names = append(names, name)
				parents = append(parents, entry)
			}
			snapshot, err := json.Marshal(labkit.GroupAssignmentSnapshot{Before: []*assignments.GroupAssignment{}, OwnedPolicyNames: names})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := journal.PlanRestore("channels-group-assignment", channelsTestGroup, snapshot); err != nil {
				t.Fatal(err)
			}
			barrier, err := journal.FixtureName("group-channels-barrier")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := journal.PlanCreateWithDependencies(channelsGrantBarrierKind, barrier, parents...); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(directory, journal.FileName())
			if err := journal.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := lab.OpenJournal(path, binding)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := reopened.Close(); err != nil {
					t.Error(err)
				}
			}()
			selected := channelsGroupBase + "/TeamsChannelsPolicy"
			owned := strings.ReplaceAll(string(template), "fixture-policy-a", names[0])
			foreign := strings.ReplaceAll(owned, names[0], "foreign-policy")
			get := func(status int, reply string) testutil.Exchange {
				return labkit.CleanupExchange("GET", selected, status, reply)
			}
			list := func(reply string) testutil.Exchange {
				return labkit.CleanupExchange("GET", channelsGroupBase, 200, reply)
			}
			absent := func() []testutil.Exchange { return []testutil.Exchange{get(404, ""), get(404, ""), list(`[]`)} }
			steps := []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery))}
			clean := scenario == "owned-observed"
			switch scenario {
			case "owned-observed":
				steps = append(steps, get(200, owned), list("["+owned+"]"), get(200, owned), labkit.CleanupExchange("DELETE", selected, 204, ""), get(404, ""), list(`[]`))
				steps = append(steps, absent()...)
			case "foreign":
				steps = append(steps, get(200, foreign), get(200, foreign))
			default:
				steps = append(steps, get(404, ""))
				steps = append(steps, absent()...)
			}
			if clean {
				for index := len(names) - 1; index >= 0; index-- {
					name := names[index]
					policyPath := "/Skype.Policy/configurations/TeamsChannelsPolicy/configuration/" + name
					deletion := labkit.CleanupExchange("DELETE", policyPath, 204, "")
					deletion.Request.JSON = json.RawMessage(`{"Identity":"` + name + `"}`)
					steps = append(steps, get(404, ""), list(`[]`), deletion, labkit.CleanupExchange("GET", policyPath, 404, ""), labkit.CleanupExchange("GET", "/Skype.Policy/configurations/TeamsChannelsPolicy", 200, `[]`))
				}
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: scenario, Steps: steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				handlers := FixtureRecoveryHandlers(t, sdk, binding)
				if len(handlers) != 3 || handlers[channelsGrantBarrierKind] == nil {
					t.Fatal("Channels fixture barrier recovery missing")
				}
				outcomes, err := reopened.Recover(ctx, handlers)
				if len(outcomes) != 4 || (err == nil) != clean {
					t.Fatal("Channels reopened journal outcome differs")
				}
				for _, outcome := range outcomes {
					if outcome.Kind == "group-channels-policy" && (outcome.Outcome == "cleaned") != clean {
						t.Fatal("Channels unknown grant released an owned parent")
					}
				}
				return testutil.Observation{}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("Channels reopened recovery differs: %v %+v", err, result.Differences())
			}
		})
	}
}

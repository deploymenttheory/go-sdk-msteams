package onlinevoicemailpolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const voicemailTestTenant = "00000000-0000-4000-8000-000000000001"
const voicemailTestGroup = "00000000-0000-4000-8000-000000000020"
const voicemailGroupPath = "/Skype.Policy/groupPolicyAssignments/" + voicemailTestGroup + "/policyTypes"

func voicemailGroupFixture(t *testing.T) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "group.json")
	raw := []byte(`{"tenant_id":"` + voicemailTestTenant + `","group_id":"` + voicemailTestGroup + `","display_name":"go-sdk-msteams acceptance policy group","mail_nickname":"go-sdk-msteams-acceptance-policy","security_enabled":true,"mail_enabled":false,"role_assignable":false,"empty_membership_verified":true}`)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE", path)
}

// Planned barriers are the durable state shared by a lost202, lost204 or
// transport failure before a receipt is recorded. No status is reconstructed
// after reopening; empty state alone cannot release either owned policy.
func TestUnitVoicemailNativeGrantBarrierReopenedRecovery(t *testing.T) {
	voicemailGroupFixture(t)
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	template, err := os.ReadFile("testdata/group_assignment_synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []string{"lost202-empty", "lost204-empty", "transport-empty", "lost-owned", "late-owned", "applied-empty", "applied-owned-read-failed", "foreign", "denied", "incomplete-list", "applied-foreign"} {
		t.Run(scenario, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "private")
			journal, err := lab.NewJournal(directory, voicemailTestTenant+"|fixture")
			if err != nil {
				t.Fatal(err)
			}
			names := []string{}
			parents := []string{}
			for _, label := range []string{"group-voicemail-a", "group-voicemail-b"} {
				name, err := journal.FixtureName(label)
				if err != nil {
					t.Fatal(err)
				}
				entry, err := journal.PlanCreate("group-voicemail-policy", name)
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
			if _, err := journal.PlanRestore("voicemail-group-assignment", voicemailTestGroup, snapshot); err != nil {
				t.Fatal(err)
			}
			barrierFixture, err := journal.FixtureName("group-voicemail-barrier")
			if err != nil {
				t.Fatal(err)
			}
			barrierID, err := journal.PlanCreateWithDependencies(voicemailGrantBarrierKind, barrierFixture, parents...)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(scenario, "applied-") {
				if err := journal.Applied(barrierID, voicemailTestGroup); err != nil {
					t.Fatal(err)
				}
			}
			file := filepath.Join(directory, journal.FileName())
			if err := journal.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := lab.OpenJournal(file, voicemailTestTenant+"|fixture")
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := reopened.Close(); err != nil {
					t.Error(err)
				}
			}()
			owned := strings.ReplaceAll(string(template), "fixture-policy-a", names[0])
			foreign := strings.ReplaceAll(owned, names[0], "foreign-policy")
			selected := voicemailGroupPath + "/OnlineVoicemailPolicy"
			get := func(status int, body string) testutil.Exchange {
				return labkit.CleanupExchange("GET", selected, status, body)
			}
			list := func(body string) testutil.Exchange {
				return labkit.CleanupExchange("GET", voicemailGroupPath, 200, body)
			}
			absent := func() []testutil.Exchange { return []testutil.Exchange{get(404, ""), get(404, ""), list(`[]`)} }
			remove := func() []testutil.Exchange {
				return []testutil.Exchange{get(200, owned), labkit.CleanupExchange("DELETE", selected, 204, ""), get(404, ""), list(`[]`)}
			}
			if scenario == "late-owned" {
				first, err := testutil.Run(t.Context(), testutil.Case{Name: "empty-before-delayed-owned", Steps: []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), get(404, ""), get(404, ""), get(404, ""), list(`[]`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					outcomes, err := reopened.Recover(ctx, FixtureRecoveryHandlers(t, sdk, voicemailTestTenant+"|fixture"))
					if err == nil || len(outcomes) != 4 {
						t.Fatal("unknown grant was cleaned before delayed owned state")
					}
					for _, outcome := range outcomes {
						if outcome.Kind == "group-voicemail-policy" && outcome.Outcome == "cleaned" {
							t.Fatal("delayed native grant lost its parent")
						}
					}
					return testutil.Observation{}
				}})
				if err != nil || !first.Passed() {
					t.Fatal("first empty recovery differs")
				}
				if err := reopened.Close(); err != nil {
					t.Fatal(err)
				}
				reopened, err = lab.OpenJournal(file, voicemailTestTenant+"|fixture")
				if err != nil {
					t.Fatal(err)
				}
			}
			steps := []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery))}
			clean := scenario == "late-owned" || scenario == "lost-owned" || scenario == "applied-empty" || scenario == "applied-owned-read-failed"
			switch scenario {
			case "lost-owned", "late-owned":
				steps = append(steps, get(200, owned), list("["+owned+"]"))
				steps = append(steps, remove()...)
				if scenario != "late-owned" {
					steps = append(steps, absent()...)
				}
			case "applied-owned-read-failed":
				steps = append([]testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", "/Skype.Policy/assignments/operations/fixture%2Foperation", 403, `{"code":"Forbidden"}`)}, steps...)
				steps = append(steps, remove()...)
				steps = append(steps, absent()...)
			case "applied-empty":
				steps = append(steps, absent()...)
				steps = append(steps, absent()...)
			case "foreign", "applied-foreign":
				steps = append(steps, get(200, foreign), get(200, foreign))
			case "denied":
				steps = append(steps, get(403, `{"code":"Forbidden"}`), get(403, `{"code":"Forbidden"}`))
			case "incomplete-list":
				steps = append(steps, get(200, owned), list(`[]`))
				steps = append(steps, remove()...)
			default:
				steps = append(steps, get(404, ""))
				steps = append(steps, absent()...)
			}
			if clean {
				for index := len(names) - 1; index >= 0; index-- {
					name := names[index]
					policyPath := "/Skype.Policy/configurations/OnlineVoicemailPolicy/configuration/" + name
					deletion := labkit.CleanupExchange("DELETE", policyPath, 204, "")
					deletion.Request.JSON = json.RawMessage(`{"Identity":"` + name + `"}`)
					steps = append(steps, get(404, ""), list(`[]`), deletion, labkit.CleanupExchange("GET", policyPath, 404, ""), labkit.CleanupExchange("GET", "/Skype.Policy/configurations/OnlineVoicemailPolicy", 200, `[]`))
				}
			}
			want := testutil.Expected{}
			if scenario == "applied-owned-read-failed" {
				want.Status = 403
				want.Error = auth.ErrForbidden
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: scenario, Steps: steps, Want: want, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				original := testutil.Observation{}
				if scenario == "applied-owned-read-failed" {
					_, response, readErr := sdk.TeamsAdminAPI.OnlineVoicemailPolicies.GetAssignmentOperation(ctx, "fixture/operation")
					if !errors.Is(readErr, auth.ErrForbidden) {
						t.Fatal("expected readonly operation failure lost")
					}
					original = testutil.Observation{Response: response, Err: readErr}
				}
				handlers := FixtureRecoveryHandlers(t, sdk, voicemailTestTenant+"|fixture")
				if len(handlers) != 3 || handlers[voicemailGrantBarrierKind] == nil {
					t.Fatal("family-specific recovery registration missing")
				}
				outcomes, err := reopened.Recover(ctx, handlers)
				expectedOutcomes := 4
				if scenario == "late-owned" {
					expectedOutcomes = 3
				}
				if len(outcomes) != expectedOutcomes || (err == nil) != clean {
					t.Fatal("reopened barrier cleanup outcome differs")
				}
				for _, outcome := range outcomes {
					if outcome.Kind == "group-voicemail-policy" && (outcome.Outcome == "cleaned") != clean {
						t.Fatal("unknown native submission released an owned parent")
					}
				}
				return original
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("reopened voicemail barrier wire differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitVoicemailBarrierRejectsForeignJournalBinding(t *testing.T) {
	t.Parallel()
	const fixture = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-group-voicemail-barrier"
	for _, entry := range []lab.Entry{
		{Kind: voicemailGrantBarrierKind, Action: "delete", Fixture: fixture, ResourceID: "00000000-0000-4000-8000-000000000021"},
		{Kind: voicemailGrantBarrierKind, Action: "delete", Fixture: "foreign-barrier", ResourceID: voicemailTestGroup},
		{Kind: "foreign-kind", Action: "delete", Fixture: fixture, ResourceID: voicemailTestGroup},
		{Kind: voicemailGrantBarrierKind, Action: "restore", Fixture: fixture, ResourceID: voicemailTestGroup},
	} {
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "foreign-barrier-binding", Want: testutil.Expected{Error: lab.ErrUnresolved}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			shared, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, voicemailTestGroup, "OnlineVoicemailPolicy", "group-voicemail")
			if err != nil {
				t.Fatal(err)
			}
			handler := newVoicemailGrantBarrier(sdk, voicemailTestGroup, shared)
			err = handler.Delete(ctx, entry)
			if !errors.Is(err, lab.ErrUnresolved) {
				t.Fatal("foreign barrier binding accepted")
			}
			return testutil.Observation{Err: err}
		}})
		if err != nil || !result.Passed() {
			t.Fatal("foreign barrier binding performed HTTP")
		}
	}
}

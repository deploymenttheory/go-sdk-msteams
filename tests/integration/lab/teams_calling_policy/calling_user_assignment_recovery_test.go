package teamscallingpolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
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

const callingUserPolicyFixture = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-calling-user-policy"
const callingUserReadPath = "/Skype.User/users/" + baselineUser + "/policies?policyType=TeamsCallingPolicy"
const callingUserWritePath = "/Skype.Policy/users/" + baselineUser + "/policies/TeamsCallingPolicy"

func callingUserSnapshot(t *testing.T) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(callingUserAssignmentSnapshot{Before: []*assignments.EffectivePolicy{}, UserID: baselineUser, OwnedPolicyName: callingUserPolicyFixture})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
func callingUserAssignedJSON(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/user_assignment_synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(raw), "fixture-policy", callingUserPolicyFixture)
}
func callingUserCompiledRequest(method, path, command string, body json.RawMessage, status int) testutil.Exchange {
	exchange := labkit.CleanupExchange(method, path, status, "")
	exchange.Request.JSON = body
	exchange.Request.Headers = http.Header{"Mpacmdlet": {"true"}, "X-Ms-Cmdletname": {command}}
	if body != nil {
		exchange.Request.Headers.Set("Content-Type", "application/json; charset=utf-8")
	}
	return exchange
}

func TestUnitCallingUserNativeNameAndNullClearPreserveEmptyReceipts(t *testing.T) {
	t.Parallel()
	for _, status := range []int{200, 204} {
		for _, clear := range []bool{false, true} {
			label := http.StatusText(status) + "-grant"
			name := new(callingUserPolicyFixture)
			if clear {
				label = http.StatusText(status) + "-null-clear"
				name = nil
			}
			t.Run(label, func(t *testing.T) {
				body, err := json.Marshal(map[string]any{"policyName": name, "additionalParameters": nil})
				if err != nil {
					t.Fatal(err)
				}
				result, err := testutil.Run(t.Context(), testutil.Case{Name: label, Steps: []testutil.Exchange{callingUserCompiledRequest("PATCH", callingUserWritePath, "Grant-CsTeamsCallingPolicy", body, status)}, Want: testutil.Expected{Status: status}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					model, response, err := sdk.TeamsAdminAPI.TeamsCallingPolicies.AssignUser(ctx, baselineUser, name)
					if model != nil {
						t.Error("empty calling user grant receipt invented a Policy")
					}
					return testutil.Observation{Response: response, Err: err}
				}})
				if err != nil || !result.Passed() {
					t.Fatalf("calling user native serializer differs: %v %+v", err, result.Differences())
				}
			})
		}
	}
}

func TestUnitCallingUserRecoveryClearsOnlySoleJournalOwnedDirectSource(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	assigned := callingUserAssignedJSON(t)
	optionalMissing := strings.ReplaceAll(strings.ReplaceAll(assigned, `"policyType":"TeamsCallingPolicy","assignmentType"`, `"assignmentType"`), `,"reference":"opaque-private-observation"`, "")
	for _, tc := range []struct {
		name, body                            string
		readStatus, clearStatus, confirmation int
		remove                                bool
		want                                  error
	}{
		{name: "owned-direct-opaque-reference", body: assigned, remove: true},
		{name: "owned-optional-type-reference-absent", body: optionalMissing, remove: true},
		{name: "already-empty", body: `[]`},
		{name: "foreign-effective-policy", body: strings.Replace(assigned, callingUserPolicyFixture, "unrelated-policy", 1), want: lab.ErrUnresolved},
		{name: "foreign-source-policy", body: strings.Replace(assigned, `"policyName":"`+callingUserPolicyFixture+`","policyType":"TeamsCallingPolicy","assignmentType"`, `"policyName":"unrelated-policy","policyType":"TeamsCallingPolicy","assignmentType"`, 1), want: lab.ErrUnresolved},
		{name: "group-source", body: strings.ReplaceAll(assigned, `"assignmentType":"Direct"`, `"assignmentType":"Group"`), want: lab.ErrUnresolved},
		{name: "unknown-source", body: strings.ReplaceAll(assigned, `"assignmentType":"Direct"`, `"assignmentType":"FutureType"`), want: lab.ErrUnresolved},
		{name: "missing-source-name", body: strings.Replace(assigned, `"policyName":"`+callingUserPolicyFixture+`","policyType":"TeamsCallingPolicy","assignmentType"`, `"policyType":"TeamsCallingPolicy","assignmentType"`, 1), want: lab.ErrUnresolved},
		{name: "missing-essential-source", body: strings.ReplaceAll(assigned, `"assignmentType":"Direct",`, ""), want: lab.ErrUnresolved},
		{name: "null-essential-source", body: strings.ReplaceAll(assigned, `"assignmentType":"Direct"`, `"assignmentType":null`), want: lab.ErrUnresolved},
		{name: "mixed-direct-group-sources", body: strings.Replace(assigned, `"reference":"opaque-private-observation"}`, `"reference":"opaque-private-observation"},{"policyName":"foreign-policy","assignmentType":"Group"}`, 1), want: lab.ErrUnresolved},
		{name: "wrong-family", body: strings.ReplaceAll(assigned, "TeamsCallingPolicy", "OtherPolicy"), want: lab.ErrUnresolved},
		{name: "denied-read", readStatus: 403, want: auth.ErrForbidden},
		{name: "denied-clear", body: assigned, clearStatus: 403, remove: true, want: auth.ErrForbidden},
		{name: "denied-confirmation", body: assigned, remove: true, confirmation: 403, want: auth.ErrForbidden},
		{name: "foreign-confirmation", body: assigned, remove: true, confirmation: 200, want: lab.ErrUnresolved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			readStatus := tc.readStatus
			if readStatus == 0 {
				readStatus = 200
			}
			steps := []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", callingUserReadPath, readStatus, tc.body)}
			if tc.remove {
				status := tc.clearStatus
				if status == 0 {
					status = 204
				}
				steps = append(steps, callingUserCompiledRequest("PATCH", callingUserWritePath, "Grant-CsTeamsCallingPolicy", json.RawMessage(`{"additionalParameters":null,"policyName":null}`), status))
				if status == 204 {
					confirmation := tc.confirmation
					if confirmation == 0 {
						confirmation = 200
					}
					body := `[]`
					if tc.name == "foreign-confirmation" {
						body = strings.ReplaceAll(assigned, callingUserPolicyFixture, "foreign-policy")
					}
					steps = append(steps, labkit.CleanupExchange("GET", callingUserReadPath, confirmation, body))
				}
			} else if tc.name == "already-empty" {
				steps = append(steps, labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`))
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				return testutil.Observation{Err: (callingUserAssignmentCleanup{sdk, baselineUser}).Restore(ctx, lab.Entry{ResourceID: baselineUser, Snapshot: callingUserSnapshot(t)})}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("calling user recovery ownership differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitCallingUserSnapshotAndForeignTargetRejectBeforeHTTP(t *testing.T) {
	t.Parallel()
	good := string(callingUserSnapshot(t))
	for _, raw := range []string{`[]`, `null`, `{}`, good + ` {}`,
		strings.Replace(good, `"before":[]`, `"before":null`, 1), strings.Replace(good, `"before":[]`, `"before":[{}]`, 1),
		strings.ReplaceAll(good, baselineUser, baselineTenant), strings.ReplaceAll(good, callingUserPolicyFixture, "foreign-policy"),
		strings.TrimSuffix(good, "}") + `,"extra":true}`,
	} {
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "invalid-user-snapshot", Want: testutil.Expected{Error: lab.ErrUnresolved}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			return testutil.Observation{Err: (callingUserAssignmentCleanup{sdk, baselineUser}).Restore(ctx, lab.Entry{ResourceID: baselineUser, Snapshot: json.RawMessage(raw)})}
		}})
		if err != nil || !result.Passed() {
			t.Fatalf("invalid calling user snapshot reached HTTP: %v %+v", err, result.Differences())
		}
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "foreign-user-entry", Want: testutil.Expected{Error: lab.ErrUnresolved}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		return testutil.Observation{Err: (callingUserAssignmentCleanup{sdk, baselineUser}).Restore(ctx, lab.Entry{ResourceID: baselineTenant, Snapshot: callingUserSnapshot(t)})}
	}})
	if err != nil || !result.Passed() {
		t.Fatal("foreign calling user reached HTTP")
	}
}

func TestUnitCallingUserPolicyDeletionRequiresVerifiedEmptyProjection(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{callingUserAssignedJSON(t), `[{"policyType":"TeamsCallingPolicy","policyName":"foreign","policySource":[]}]`, `[{}]`} {
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "calling-user-policy-delete-guard", Steps: []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", callingUserReadPath, 200, body)}, Want: testutil.Expected{Error: lab.ErrUnresolved}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			handler := callingUserOwnedPolicyCleanup{callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies}, callingUserAssignmentCleanup{sdk, baselineUser}}
			return testutil.Observation{Err: handler.Delete(ctx, lab.Entry{Fixture: callingUserPolicyFixture, ResourceID: callingUserPolicyFixture})}
		}})
		if err != nil || !result.Passed() {
			t.Fatalf("calling user guard allowed deletion: %v %+v", err, result.Differences())
		}
	}
}

func TestUnitCallingUserRecoveryResumesWithCallerOwnedFreshContext(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "calling-user-fresh-recovery", Steps: []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`), labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		handler := callingUserAssignmentCleanup{sdk, baselineUser}
		entry := lab.Entry{ResourceID: baselineUser, Snapshot: callingUserSnapshot(t)}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if !errors.Is(handler.Restore(cancelled, entry), context.Canceled) {
			t.Error("calling user recovery lost cancellation")
		}
		return testutil.Observation{Err: handler.Restore(ctx, entry)}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("calling user fresh recovery differs: %v %+v", err, result.Differences())
	}
}

func TestUnitCallingUserPolicyDeletionFollowsIndependentEmptyRead(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	const base = "/Skype.Policy/configurations/TeamsCallingPolicy"
	const item = base + "/configuration/" + callingUserPolicyFixture
	list := callingUserCompiledRequest("GET", base, "Get-CsTeamsCallingPolicy", nil, 200)
	list.Reply.Body = []byte(`[]`)
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "verified-user-empty-parent-delete", Steps: []testutil.Exchange{
		labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`),
		callingUserCompiledRequest("DELETE", item, "Remove-CsTeamsCallingPolicy", json.RawMessage(`{"Identity":"`+callingUserPolicyFixture+`"}`), 204),
		callingUserCompiledRequest("GET", item, "Get-CsTeamsCallingPolicy", nil, 404), list,
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		handler := callingUserOwnedPolicyCleanup{callingPolicyCleanup{sdk.TeamsAdminAPI.TeamsCallingPolicies}, callingUserAssignmentCleanup{sdk, baselineUser}}
		return testutil.Observation{Err: handler.Delete(ctx, lab.Entry{Fixture: callingUserPolicyFixture, ResourceID: callingUserPolicyFixture})}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("guarded user policy deletion differs: %v %+v", err, result.Differences())
	}
}

func TestUnitCallingUserFixtureRecoveryRegistrationUsesStrictBoundUser(t *testing.T) {
	raw, err := json.Marshal(baselineFixture())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "user.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MSTEAMS_LAB_USER_FIXTURE_FILE", path)
	t.Setenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE", "")
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "fixture-bound-user-handler", Steps: []testutil.Exchange{
		labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`), labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`),
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		handlers := FixtureRecoveryHandlers(t, sdk, baselineTenant+"|bound")
		if len(handlers) != 4 || handlers["user-calling-policy"] == nil || handlers["calling-user-assignment"] == nil || handlers["calling-owned-user-restore"] == nil || handlers["owned-user-calling-policy"] == nil {
			t.Fatal("calling user recovery registration differs")
		}
		return testutil.Observation{Err: handlers["calling-user-assignment"].Restore(ctx, lab.Entry{ResourceID: baselineUser, Snapshot: callingUserSnapshot(t)})}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("calling user fixture recovery differs: %v %+v", err, result.Differences())
	}
}

func TestUnitCallingUserOptionalSourcePresenceRemainsPrivateAndNotAuthority(t *testing.T) {
	t.Parallel()
	raw := `[{"policyType":"TeamsCallingPolicy","policyName":"` + callingUserPolicyFixture + `","policySource":[{"policyName":"` + callingUserPolicyFixture + `","assignmentType":"Direct"}]}]`
	var values []*assignments.EffectivePolicy
	if json.Unmarshal([]byte(raw), &values) != nil || !ownedCallingUserAssignment(values, callingUserPolicyFixture) {
		t.Fatal("optional source getters became ownership prerequisites")
	}
	projection, err := projectCallingUserBaseline(values)
	if err != nil || projection[0].Sources[0].Reference != nil || projection[0].Sources[0].PolicyType != nil {
		t.Fatal("optional absent getters did not project as nullable")
	}
	if _, ok := values[0].PolicySource[0].RawFields["reference"]; ok {
		t.Fatal("private absent reference was manufactured")
	}
	if _, ok := values[0].PolicySource[0].RawFields["policyType"]; ok {
		t.Fatal("private absent source type was manufactured")
	}
	explicit := strings.Replace(raw, `"assignmentType":"Direct"}`, `"assignmentType":"Direct","reference":null,"policyType":null}`, 1)
	var nulls []*assignments.EffectivePolicy
	if json.Unmarshal([]byte(explicit), &nulls) != nil || !ownedCallingUserAssignment(nulls, callingUserPolicyFixture) {
		t.Fatal("optional null source getters changed ownership")
	}
	if _, ok := nulls[0].PolicySource[0].RawFields["reference"]; !ok {
		t.Fatal("private explicit null reference was lost")
	}
	if _, ok := nulls[0].PolicySource[0].RawFields["policyType"]; !ok {
		t.Fatal("private explicit null source type was lost")
	}
}

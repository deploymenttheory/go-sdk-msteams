package teamscallingpolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const ownedUserA = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-calling-baseline-a"
const ownedUserB = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-calling-baseline-b"

type callingLostReplyTransport func(*http.Request) (*http.Response, error)

func (f callingLostReplyTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func ownedUserJSON(t *testing.T, name string) string {
	t.Helper()
	return strings.ReplaceAll(callingUserAssignedJSON(t), callingUserPolicyFixture, name)
}

func TestUnitCallingOwnedUserReopenedOuterIntentPreservesOriginalEmpty(t *testing.T) {
	fixture, err := json.Marshal(baselineFixture())
	if err != nil {
		t.Fatal(err)
	}
	fixtureFile := filepath.Join(t.TempDir(), "user.json")
	if err := os.WriteFile(fixtureFile, fixture, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MSTEAMS_LAB_USER_FIXTURE_FILE", fixtureFile)
	t.Setenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE", "")
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"before-seed", "seed-a", "owned-b", "lost-b-reply", "foreign", "denied-clear"} {
		t.Run(state, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "journals")
			journal, err := lab.NewJournal(directory, baselineTenant+"|bound")
			if err != nil {
				t.Fatal(err)
			}
			a, _ := journal.FixtureName("calling-baseline-a")
			b, _ := journal.FixtureName("calling-baseline-b")
			for _, name := range []string{a, b} {
				id, err := journal.PlanCreate("owned-user-calling-policy", name)
				if err != nil {
					t.Fatal(err)
				}
				if err := journal.Applied(id, name); err != nil {
					t.Fatal(err)
				}
			}
			snapshot, err := json.Marshal(callingOwnedUserSnapshot{Before: []*assignments.EffectivePolicy{}, UserID: baselineUser, PolicyA: a, PolicyB: b})
			if err != nil {
				t.Fatal(err)
			}
			id, err := journal.PlanRestore("calling-owned-user-restore", baselineUser, snapshot)
			if err != nil {
				t.Fatal(err)
			}
			if state == "owned-b" {
				if err := journal.Applied(id, baselineUser); err != nil {
					t.Fatal(err)
				}
			}
			file := filepath.Join(directory, journal.FileName())
			if err := journal.Close(); err != nil {
				t.Fatal(err)
			}
			body := ownedUserJSON(t, a)
			if state == "before-seed" {
				body = `[]`
			}
			if state == "owned-b" || state == "lost-b-reply" || state == "denied-clear" {
				body = ownedUserJSON(t, b)
			}
			if state == "foreign" {
				body = ownedUserJSON(t, "foreign-policy")
			}
			steps := []testutil.Exchange{}
			steps = append(steps, labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", callingUserReadPath, 200, body))
			unresolved := state == "foreign" || state == "denied-clear"
			if state == "before-seed" {
				steps = append(steps, labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`))
			} else if state != "foreign" {
				status := 204
				if state == "denied-clear" {
					status = 403
				}
				steps = append(steps, callingUserCompiledRequest("PATCH", callingUserWritePath, "Grant-CsTeamsCallingPolicy", json.RawMessage(`{"additionalParameters":null,"policyName":null}`), status))
				if !unresolved {
					steps = append(steps, labkit.CleanupExchange("GET", callingUserReadPath, 200, `[]`))
				}
			}
			for _, name := range []string{b, a} {
				guardBody := `[]`
				if unresolved {
					guardBody = body
				}
				steps = append(steps, labkit.CleanupExchange("GET", callingUserReadPath, 200, guardBody))
				if !unresolved {
					base := "/Skype.Policy/configurations/TeamsCallingPolicy"
					path := base + "/configuration/" + name
					list := callingUserCompiledRequest("GET", base, "Get-CsTeamsCallingPolicy", nil, 200)
					list.Reply.Body = []byte(`[]`)
					steps = append(steps, callingUserCompiledRequest("DELETE", path, "Remove-CsTeamsCallingPolicy", json.RawMessage(`{"Identity":"`+name+`"}`), 204), callingUserCompiledRequest("GET", path, "Get-CsTeamsCallingPolicy", nil, 404), list)
				}
			}
			want := error(nil)
			if unresolved {
				want = lab.ErrCleanup
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: state, Steps: steps, Want: testutil.Expected{Error: want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				if state == "lost-b-reply" {
					writes := 0
					lostClient, err := msteams.NewClient(&auth.Config{Method: auth.SuppliedTokens, TenantID: baselineTenant, IdentityID: "fixture-identity", TokenMode: auth.Application, AccessTokens: map[string]auth.Token{auth.TeamsAdminAudience: {AccessToken: "synthetic-offline-token", ExpiresAt: time.Now().Add(time.Hour)}}}, msteams.WithHTTPClient(&http.Client{Transport: callingLostReplyTransport(func(request *http.Request) (*http.Response, error) {
						writes++
						body, err := io.ReadAll(request.Body)
						if err != nil || request.Method != "PATCH" || request.URL.Path != callingUserWritePath {
							t.Fatal("lost B experiment used unexpected request")
						}
						var payload struct {
							PolicyName *string `json:"policyName"`
						}
						if json.Unmarshal(body, &payload) != nil || payload.PolicyName == nil || *payload.PolicyName != b {
							t.Fatal("lost B request differs")
						}
						return nil, io.ErrUnexpectedEOF
					})}))
					if err != nil {
						t.Fatal("lost-reply client unavailable")
					}
					lostErr := (callingOwnedUserCleanup{callingUserAssignmentCleanup{lostClient, baselineUser}}).grant(ctx, &b)
					if err := lostClient.Close(); err != nil {
						t.Fatal("lost-reply client close failed")
					}
					if !errors.Is(lostErr, client.ErrTransport) || writes != 1 {
						t.Fatalf("ambiguous B write became qualified or replayed: error type %T, attempts %d", lostErr, writes)
					}
				}
				// New local journal and handler instances model a fresh recovery process.
				reopened, err := lab.OpenJournal(file, baselineTenant+"|bound")
				if err != nil {
					return testutil.Observation{Err: err}
				}
				defer func() {
					if err := reopened.Close(); err != nil {
						t.Error("journal close failed")
					}
				}()
				handlers := FixtureRecoveryHandlers(t, sdk, baselineTenant+"|bound")
				cancelled, cancel := context.WithCancel(ctx)
				cancel()
				if _, err := reopened.Recover(cancelled, handlers); !errors.Is(err, context.Canceled) {
					t.Fatal("cancelled recovery performed cleanup")
				}
				results, err := reopened.Recover(ctx, handlers)
				if len(results) != 3 {
					t.Error("outer restoration and both policies were not recovered")
				}
				for _, result := range results {
					if (result.Outcome == "cleaned") == unresolved {
						t.Error("reopened cleanup ownership outcome differs")
					}
				}
				return testutil.Observation{Err: err}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("reopened outer cleanup differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitCallingOwnedNonemptyBaselineUsesNativeGrantAndIndependentRead(t *testing.T) {
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	var baseline []*assignments.EffectivePolicy
	if err := json.Unmarshal([]byte(ownedUserJSON(t, ownedUserA)), &baseline); err != nil {
		t.Fatal(err)
	}
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "restore-owned-nonempty", Steps: []testutil.Exchange{
		labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)),
		labkit.CleanupExchange("GET", callingUserReadPath, 200, ownedUserJSON(t, ownedUserB)),
		callingUserCompiledRequest("PATCH", callingUserWritePath, "Grant-CsTeamsCallingPolicy", json.RawMessage(`{"additionalParameters":null,"policyName":"`+ownedUserA+`"}`), 204),
		labkit.CleanupExchange("GET", callingUserReadPath, 200, ownedUserJSON(t, ownedUserA)),
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		h := callingOwnedUserCleanup{callingUserAssignmentCleanup{sdk, baselineUser}}
		return testutil.Observation{Err: h.restoreOwnedBaseline(ctx, ownedUserA, ownedUserB, baseline)}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("owned baseline restoration differs: %v %+v", err, result.Differences())
	}
}

func TestUnitCallingOwnedBaselineRefusesUnprovenReplacementBeforeWrite(t *testing.T) {
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	var baseline []*assignments.EffectivePolicy
	if err := json.Unmarshal([]byte(ownedUserJSON(t, ownedUserA)), &baseline); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`[]`, ownedUserJSON(t, ownedUserA), ownedUserJSON(t, "foreign-policy"), strings.ReplaceAll(ownedUserJSON(t, ownedUserB), `"assignmentType":"Direct"`, `"assignmentType":"Group"`)} {
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "unproven-owned-B", Want: testutil.Expected{Error: lab.ErrUnresolved}, Steps: []testutil.Exchange{
			labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", callingUserReadPath, 200, body),
		}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			return testutil.Observation{Err: (callingOwnedUserCleanup{callingUserAssignmentCleanup{sdk, baselineUser}}).restoreOwnedBaseline(ctx, ownedUserA, ownedUserB, baseline)}
		}})
		if err != nil || !result.Passed() {
			t.Fatalf("unproven B was written: %v %+v", err, result.Differences())
		}
	}
}

func TestUnitCallingOwnedOriginalSnapshotRejectsForeignIncompleteAndNonempty(t *testing.T) {
	good, err := json.Marshal(callingOwnedUserSnapshot{Before: []*assignments.EffectivePolicy{}, UserID: baselineUser, PolicyA: ownedUserA, PolicyB: ownedUserB})
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{}`, `null`, string(good) + ` {}`,
		strings.Replace(string(good), `"before":[]`, `"before":null`, 1),
		strings.Replace(string(good), `"before":[]`, `"before":[{}]`, 1),
		strings.ReplaceAll(string(good), baselineUser, baselineTenant),
		strings.Replace(string(good), ownedUserB, strings.Replace(ownedUserB, "aaaaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbbbb", 1), 1),
		strings.Replace(string(good), ownedUserB, ownedUserA, 1),
		strings.Replace(string(good), ownedUserB, "foreign-policy", 1),
		strings.TrimSuffix(string(good), "}") + `,"extra":true}`,
	} {
		result, err := testutil.Run(t.Context(), testutil.Case{Name: "invalid-owned-original", Want: testutil.Expected{Error: lab.ErrUnresolved}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			return testutil.Observation{Err: (callingOwnedUserCleanup{callingUserAssignmentCleanup{sdk, baselineUser}}).Restore(ctx, lab.Entry{ResourceID: baselineUser, Snapshot: json.RawMessage(raw)})}
		}})
		if err != nil || !result.Passed() {
			t.Fatalf("invalid owned snapshot reached HTTP: %v %+v", err, result.Differences())
		}
	}
}

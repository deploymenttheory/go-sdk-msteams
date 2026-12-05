package labkit_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

const recoveryGroup = "00000000-0000-4000-8000-000000000020"
const recoveryTenant = "00000000-0000-4000-8000-000000000001"
const ownedRun = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-"

func TestUnitEmptyPolicyGroupBindsPrivateFixtureAndRedactsFormatting(t *testing.T) {
	t.Parallel()
	fixture := map[string]any{"tenant_id": recoveryTenant, "group_id": recoveryGroup, "display_name": "go-sdk-msteams acceptance policy group", "mail_nickname": "go-sdk-msteams-acceptance-policy", "security_enabled": true, "mail_enabled": false, "role_assignable": false, "empty_membership_verified": true}
	for _, tc := range []struct {
		name, key string
		value     any
		trailing  string
		valid     bool
		omit      bool
	}{
		{name: "valid", valid: true}, {name: "wrong-tenant", key: "tenant_id", value: recoveryGroup},
		{name: "invalid-group", key: "group_id", value: "not-a-group"}, {name: "wrong-name", key: "display_name", value: "foreign"},
		{name: "wrong-nickname", key: "mail_nickname", value: "foreign"}, {name: "not-security", key: "security_enabled", value: false},
		{name: "mail", key: "mail_enabled", value: true}, {name: "role-assignable", key: "role_assignable", value: true},
		{name: "membership-unverified", key: "empty_membership_verified", value: false}, {name: "unknown-field", key: "extra", value: true},
		{name: "trailing", trailing: " {}"},
		{name: "missing-mail-proof", key: "mail_enabled", omit: true},
		{name: "missing-role-proof", key: "role_assignable", omit: true},
		{name: "null-mail-proof", key: "mail_enabled", value: nil},
		{name: "null-role-proof", key: "role_assignable", value: nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			current := map[string]any{}
			for k, v := range fixture {
				current[k] = v
			}
			if tc.key != "" {
				current[tc.key] = tc.value
				if tc.omit {
					delete(current, tc.key)
				}
			}
			raw, err := json.Marshal(current)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "group.json")
			if err := os.WriteFile(path, append(raw, []byte(tc.trailing)...), 0o600); err != nil {
				t.Fatal(err)
			}
			value, err := labkit.ReadEmptyPolicyGroup(path, recoveryTenant+"|binding")
			if !tc.valid {
				if !errors.Is(err, lab.ErrUnresolved) {
					t.Fatal("unqualified fixture accepted")
				}
				return
			}
			if err != nil || value.TenantID != recoveryTenant || value.GroupID != recoveryGroup {
				t.Fatal("bound fixture differs")
			}
			for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
				text := fmt.Sprintf(format, value)
				if strings.Contains(text, recoveryTenant) || strings.Contains(text, recoveryGroup) || strings.Contains(text, "acceptance") {
					t.Fatal("private fixture formatting disclosed fields")
				}
			}
			if _, err := labkit.ReadEmptyPolicyGroup(path, recoveryTenant); !errors.Is(err, lab.ErrUnresolved) {
				t.Fatal("unbound identity accepted")
			}
		})
	}
	if _, err := labkit.ReadEmptyPolicyGroup(filepath.Join(t.TempDir(), "missing"), recoveryTenant+"|binding"); !errors.Is(err, lab.ErrUnresolved) {
		t.Fatal("missing private fixture accepted")
	}
}

func TestUnitGroupRecoveryConstructorRejectsInvalidBindings(t *testing.T) {
	t.Parallel()
	service := &assignments.Service{}
	for _, tc := range []struct {
		service            *assignments.Service
		group, kind, label string
	}{
		{nil, recoveryGroup, "TeamsCallingPolicy", "group-calling"},
		{service, "foreign", "TeamsCallingPolicy", "group-calling"},
		{service, recoveryGroup, "", "group-calling"},
		{service, recoveryGroup, "TeamsCallingPolicy/foreign", "group-calling"},
		{service, recoveryGroup, "TeamsCallingPolicy", "foreign"},
		{service, recoveryGroup, "TeamsCallingPolicy", "group-calling.*"},
	} {
		if _, err := labkit.NewGroupAssignmentRecovery(tc.service, tc.group, tc.kind, tc.label); !errors.Is(err, lab.ErrUnresolved) {
			t.Fatal("invalid constructor binding accepted")
		}
	}
}

func recoverySnapshot(label string) json.RawMessage {
	return json.RawMessage(`{"before":[],"owned_policy_names":["` + ownedRun + label + `-a","` + ownedRun + label + `-b"]}`)
}

func TestUnitGroupRecoveryUsesSameOwnedSnapshotInterfaceForBothFamilies(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := os.ReadFile("testdata/group_assignment.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range []struct{ kind, label string }{{"TeamsCallingPolicy", "group-calling"}, {"TeamsMessagingPolicy", "group-messaging"}} {
		t.Run(family.kind, func(t *testing.T) {
			const base = "/Skype.Policy/groupPolicyAssignments/" + recoveryGroup + "/policyTypes"
			path := base + "/" + family.kind
			policyA, policyB := ownedRun+family.label+"-a", ownedRun+family.label+"-b"
			for _, tc := range []struct {
				name, policyName string
				snapshot         json.RawMessage
				status           int
				remove           bool
				want             error
			}{
				{name: "owned-first", policyName: policyA, remove: true}, {name: "owned-second", policyName: "Tag:" + policyB, remove: true},
				{name: "foreign-policy", policyName: "unrelated-policy", want: lab.ErrUnresolved},
				{name: "legacy-present", policyName: policyA, snapshot: json.RawMessage(`[]`), want: lab.ErrUnresolved},
				{name: "legacy-absent", snapshot: json.RawMessage(`[]`), status: 404},
				{name: "other-run", policyName: strings.Replace(policyA, "aaaaaaaaaaaaaaaaaaaaaaaaaa", "bbbbbbbbbbbbbbbbbbbbbbbbbb", 1), want: lab.ErrUnresolved},
				{name: "denied-read", status: 403, want: auth.ErrForbidden},
			} {
				t.Run(tc.name, func(t *testing.T) {
					status := tc.status
					if status == 0 {
						status = 200
					}
					body := strings.ReplaceAll(strings.ReplaceAll(string(assigned), "TeamsCallingPolicy", family.kind), "fixture-policy-a", tc.policyName)
					steps := []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", path, status, body)}
					if tc.remove {
						steps = append(steps, labkit.CleanupExchange("DELETE", path, 204, ""), labkit.CleanupExchange("GET", path, 404, ""), labkit.CleanupExchange("GET", base, 200, `[]`))
					}
					if status == 404 {
						steps = append(steps, labkit.CleanupExchange("GET", path, 404, ""), labkit.CleanupExchange("GET", base, 200, `[]`))
					}
					snapshot := tc.snapshot
					if snapshot == nil {
						snapshot = recoverySnapshot(family.label)
					}
					result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
						handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, recoveryGroup, family.kind, family.label)
						if err != nil {
							return testutil.Observation{Err: err}
						}
						return testutil.Observation{Err: handler.Restore(ctx, lab.Entry{ResourceID: recoveryGroup, Snapshot: snapshot})}
					}})
					if err != nil || !result.Passed() {
						t.Fatalf("owned group recovery differs: %v %+v", err, result.Differences())
					}
				})
			}
			handler, err := labkit.NewGroupAssignmentRecovery(&assignments.Service{}, recoveryGroup, family.kind, family.label)
			if err != nil {
				t.Fatal(err)
			}
			for _, raw := range []string{`null`, `{}`, `{`, `[{}]`, `{"before":null,"owned_policy_names":[]}`, `{"before":[],"owned_policy_names":["foreign-a","foreign-b"]}`, `{"before":[],"owned_policy_names":["` + policyA + `","msteams-sdk-bbbbbbbbbbbbbbbbbbbbbbbbbb-` + family.label + `-b"]}`, `{"before":[],"owned_policy_names":[],"extra":true}`, `[] {}`} {
				if !errors.Is(handler.Restore(t.Context(), lab.Entry{ResourceID: recoveryGroup, Snapshot: json.RawMessage(raw)}), lab.ErrUnresolved) {
					t.Fatal("unverifiable snapshot accepted")
				}
			}
			if !errors.Is(handler.Restore(t.Context(), lab.Entry{ResourceID: recoveryTenant, Snapshot: recoverySnapshot(family.label)}), lab.ErrUnresolved) {
				t.Fatal("foreign group accepted")
			}
		})
	}
}

type cleanupReceipt struct{ deleted bool }

func (*cleanupReceipt) Resolve(context.Context, lab.Entry) (string, error) { return "owned", nil }
func (h *cleanupReceipt) Delete(context.Context, lab.Entry) error          { h.deleted = true; return nil }
func (*cleanupReceipt) Restore(context.Context, lab.Entry) error           { return lab.ErrUnresolved }

func TestUnitGroupAbsenceAndParentDeletionRefuseIncompleteForeignOrUncertainLists(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := os.ReadFile("testdata/group_assignment.json")
	if err != nil {
		t.Fatal(err)
	}
	const path = "/Skype.Policy/groupPolicyAssignments/" + recoveryGroup + "/policyTypes/TeamsCallingPolicy"
	body := string(assigned)
	for _, tc := range []struct {
		name     string
		status   int
		list     string
		selected bool
		want     error
		deleted  bool
	}{
		{name: "verified-absence", status: 200, list: `[]`, deleted: true},
		{name: "selected-still-present", selected: true, want: lab.ErrUnresolved},
		{name: "listed-still-present", status: 200, list: `[` + body + `]`, want: lab.ErrUnresolved},
		{name: "foreign-group", status: 200, list: `[` + strings.ReplaceAll(body, recoveryGroup, recoveryTenant) + `]`, want: lab.ErrUnresolved},
		{name: "incomplete-row", status: 200, list: `[{"policyType":"OtherPolicy"}]`, want: lab.ErrUnresolved},
		{name: "null-row", status: 200, list: `[null]`, want: lab.ErrUnresolved},
		{name: "duplicate-other-type", status: 200, list: `[` + strings.ReplaceAll(body, "TeamsCallingPolicy", "OtherPolicy") + `,` + strings.ReplaceAll(body, "TeamsCallingPolicy", "OtherPolicy") + `]`, want: lab.ErrUnresolved},
		{name: "missing-rank", status: 200, list: `[{"groupId":"` + recoveryGroup + `","policyType":"OtherPolicy","policyName":"unrelated"}]`, want: lab.ErrUnresolved},
		{name: "denied-list", status: 403, list: `{}`, want: auth.ErrForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selectedStatus, selectedBody := 404, ""
			if tc.selected {
				selectedStatus, selectedBody = 200, body
			}
			steps := []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", path, selectedStatus, selectedBody)}
			if !tc.selected {
				steps = append(steps, labkit.CleanupExchange("GET", "/Skype.Policy/groupPolicyAssignments/"+recoveryGroup+"/policyTypes", tc.status, tc.list))
			}
			parent := &cleanupReceipt{}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Error: tc.want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, recoveryGroup, "TeamsCallingPolicy", "group-calling")
				if err != nil {
					return testutil.Observation{Err: err}
				}
				return testutil.Observation{Err: handler.GuardPolicyCleanup(parent).Delete(ctx, lab.Entry{})}
			}})
			if err != nil || !result.Passed() || parent.deleted != tc.deleted {
				t.Fatalf("uncertain group parent deletion differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitGroupRecoveryRetainsDeleteAndConfirmationDenialIdentity(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/group_assignment.json")
	if err != nil {
		t.Fatal(err)
	}
	assigned := strings.ReplaceAll(string(raw), "fixture-policy-a", ownedRun+"group-calling-a")
	const path = "/Skype.Policy/groupPolicyAssignments/" + recoveryGroup + "/policyTypes/TeamsCallingPolicy"
	for _, tc := range []struct {
		name         string
		removeStatus int
		confirm      bool
	}{{"delete-denied", 403, false}, {"confirmation-denied", 204, true}} {
		t.Run(tc.name, func(t *testing.T) {
			steps := []testutil.Exchange{labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)), labkit.CleanupExchange("GET", path, 200, assigned), labkit.CleanupExchange("DELETE", path, tc.removeStatus, "")}
			if tc.confirm {
				steps = append(steps, labkit.CleanupExchange("GET", path, 403, ""))
			}
			result, err := testutil.Run(t.Context(), testutil.Case{Name: tc.name, Steps: steps, Want: testutil.Expected{Error: auth.ErrForbidden}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, recoveryGroup, "TeamsCallingPolicy", "group-calling")
				if err != nil {
					return testutil.Observation{Err: err}
				}
				return testutil.Observation{Err: handler.Restore(ctx, lab.Entry{ResourceID: recoveryGroup, Snapshot: recoverySnapshot("group-calling")})}
			}})
			if err != nil || !result.Passed() {
				t.Fatalf("recovery denial identity differs: %v %+v", err, result.Differences())
			}
		})
	}
}

func TestUnitGroupRecoveryCanResumeWithCallerOwnedFreshContext(t *testing.T) {
	t.Parallel()
	discovery, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/internal/configapi/testdata/service_discovery.json")
	if err != nil {
		t.Fatal(err)
	}
	const base = "/Skype.Policy/groupPolicyAssignments/" + recoveryGroup + "/policyTypes"
	const path = base + "/TeamsCallingPolicy"
	result, err := testutil.Run(t.Context(), testutil.Case{Name: "cancelled-then-fresh-recovery", Steps: []testutil.Exchange{
		labkit.CleanupExchange("GET", "/Teams.Tenant/serviceDiscovery", 200, string(discovery)),
		labkit.CleanupExchange("GET", path, 404, ""), labkit.CleanupExchange("GET", path, 404, ""), labkit.CleanupExchange("GET", base, 200, `[]`),
	}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		handler, err := labkit.NewGroupAssignmentRecovery(sdk.TeamsAdminAPI.PolicyAssignments, recoveryGroup, "TeamsCallingPolicy", "group-calling")
		if err != nil {
			return testutil.Observation{Err: err}
		}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		entry := lab.Entry{ResourceID: recoveryGroup, Snapshot: recoverySnapshot("group-calling")}
		if !errors.Is(handler.Restore(cancelled, entry), context.Canceled) {
			t.Error("cancelled restoration must retain cancellation")
		}
		return testutil.Observation{Err: handler.Restore(ctx, entry)}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("fresh recovery context differs: %v %+v", err, result.Differences())
	}
}

package teamsmessagingpolicyacc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type assignmentGroupFixture struct {
	TenantID                string `json:"tenant_id"`
	GroupID                 string `json:"group_id"`
	DisplayName             string `json:"display_name"`
	MailNickname            string `json:"mail_nickname"`
	SecurityEnabled         bool   `json:"security_enabled"`
	MailEnabled             bool   `json:"mail_enabled"`
	RoleAssignable          bool   `json:"role_assignable"`
	EmptyMembershipVerified bool   `json:"empty_membership_verified"`
}

func loadAssignmentGroupFixture(t *testing.T, binding string) assignmentGroupFixture {
	t.Helper()
	raw, err := labkit.PrivateFile(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"))
	if err != nil {
		t.Fatal("explicit private assignment-group fixture is required")
	}
	defer clear(raw)
	var fixture assignmentGroupFixture
	tenant, _, ok := strings.Cut(binding, "|")
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&fixture) != nil || d.Decode(new(any)) != io.EOF || !ok || !strings.EqualFold(fixture.TenantID, tenant) || !labkit.DirectoryID.MatchString(fixture.GroupID) || fixture.DisplayName != "go-sdk-msteams acceptance policy group" || fixture.MailNickname != "go-sdk-msteams-acceptance-policy" || !fixture.SecurityEnabled || fixture.MailEnabled || fixture.RoleAssignable || !fixture.EmptyMembershipVerified {
		t.Fatal("assignment group ownership or tenant binding differs")
	}
	return fixture
}

type groupAssignmentCleanup struct {
	sdk     *msteams.Client
	groupID string
}

type groupAssignmentSnapshot struct {
	Before           []*assignments.GroupAssignment `json:"before"`
	OwnedPolicyNames []string                       `json:"owned_policy_names"`
}

var ownedGroupPolicyA = regexp.MustCompile(`^msteams-sdk-[a-z2-7]{26,64}-group-messaging-a$`)

func groupRestorePolicies(raw []byte) ([]string, error) {
	// Legacy empty snapshots can establish already-restored state, but cannot
	// authorize deleting an assignment whose policy ownership was not recorded.
	if bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) {
		return nil, nil
	}
	var snapshot groupAssignmentSnapshot
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&snapshot) != nil || d.Decode(new(any)) != io.EOF || snapshot.Before == nil || len(snapshot.Before) != 0 || len(snapshot.OwnedPolicyNames) != 2 {
		return nil, lab.ErrUnresolved
	}
	names := snapshot.OwnedPolicyNames
	if !ownedGroupPolicyA.MatchString(names[0]) || names[1] != strings.TrimSuffix(names[0], "group-messaging-a")+"group-messaging-b" {
		return nil, lab.ErrUnresolved
	}
	return names, nil
}

func (groupAssignmentCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}

func (groupAssignmentCleanup) Delete(context.Context, lab.Entry) error { return lab.ErrUnresolved }

func (h groupAssignmentCleanup) absent(ctx context.Context) (bool, error) {
	_, _, err := h.sdk.TeamsAdminAPI.PolicyAssignments.GetGroup(ctx, h.groupID, "TeamsMessagingPolicy")
	if !labkit.IsHTTP(err, 404) {
		return false, err
	}
	values, _, err := h.sdk.TeamsAdminAPI.PolicyAssignments.ListGroup(ctx, h.groupID)
	if err != nil {
		return false, err
	}
	for _, value := range values {
		if value == nil || value.PolicyType == nil {
			return false, lab.ErrUnresolved
		}
		if strings.EqualFold(*value.PolicyType, "TeamsMessagingPolicy") {
			return false, nil
		}
	}
	return true, nil
}

func (h groupAssignmentCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	if entry.ResourceID != h.groupID || !labkit.DirectoryID.MatchString(h.groupID) {
		return lab.ErrUnresolved
	}
	names, err := groupRestorePolicies(entry.Snapshot)
	if err != nil {
		return err
	}
	current, _, err := h.sdk.TeamsAdminAPI.PolicyAssignments.GetGroup(ctx, h.groupID, "TeamsMessagingPolicy")
	if labkit.IsHTTP(err, 404) {
		return labkit.ObserveUntil(ctx, h.absent)
	}
	if err != nil {
		return err
	}
	if len(names) == 0 || current == nil || current.GroupID == nil || !strings.EqualFold(*current.GroupID, h.groupID) || current.PolicyType == nil || *current.PolicyType != "TeamsMessagingPolicy" || current.PolicyName == nil || (!labkit.SamePolicyName(*current.PolicyName, names[0]) && !labkit.SamePolicyName(*current.PolicyName, names[1])) {
		return lab.ErrUnresolved
	}
	if _, _, err := h.sdk.TeamsAdminAPI.PolicyAssignments.DeleteGroup(ctx, h.groupID, "TeamsMessagingPolicy"); err != nil && !labkit.IsHTTP(err, 404) {
		return err
	}
	return labkit.ObserveUntil(ctx, h.absent)
}

// Never delete a policy while this fixture still has an assignment: recovery
// continues independent entries after a failure, so enforce the dependency here.
type groupOwnedPolicyCleanup struct {
	messagingPolicyCleanup
	assignment groupAssignmentCleanup
}

func (h groupOwnedPolicyCleanup) Delete(ctx context.Context, entry lab.Entry) error {
	absent, err := h.assignment.absent(ctx)
	if err != nil {
		return err
	}
	if !absent {
		return lab.ErrUnresolved
	}
	return h.messagingPolicyCleanup.Delete(ctx, entry)
}

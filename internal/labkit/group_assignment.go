package labkit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
)

// EmptyPolicyGroup is the private, tenant-bound empty acceptance fixture.
// Formatting is redacted; callers pass only its selected IDs to SDK/oracle reads.
type EmptyPolicyGroup struct {
	TenantID                string `json:"tenant_id"`
	GroupID                 string `json:"group_id"`
	DisplayName             string `json:"display_name"`
	MailNickname            string `json:"mail_nickname"`
	SecurityEnabled         bool   `json:"security_enabled"`
	MailEnabled             bool   `json:"mail_enabled"`
	RoleAssignable          bool   `json:"role_assignable"`
	EmptyMembershipVerified bool   `json:"empty_membership_verified"`
}

func ReadEmptyPolicyGroup(path, binding string) (EmptyPolicyGroup, error) {
	raw, err := PrivateFile(path)
	if err != nil {
		return EmptyPolicyGroup{}, lab.ErrUnresolved
	}
	defer clear(raw)
	// A missing/null false-valued proof must not become an affirmative claim
	// that the fixture is mail-disabled and not role-assignable.
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 8 {
		return EmptyPolicyGroup{}, lab.ErrUnresolved
	}
	for _, key := range []string{"security_enabled", "mail_enabled", "role_assignable", "empty_membership_verified"} {
		var proof *bool
		if json.Unmarshal(fields[key], &proof) != nil || proof == nil {
			return EmptyPolicyGroup{}, lab.ErrUnresolved
		}
	}
	var fixture EmptyPolicyGroup
	tenant, _, ok := strings.Cut(binding, "|")
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&fixture) != nil || d.Decode(new(any)) != io.EOF || !ok || !DirectoryID.MatchString(fixture.TenantID) || !strings.EqualFold(fixture.TenantID, tenant) || !DirectoryID.MatchString(fixture.GroupID) || fixture.DisplayName != "go-sdk-msteams acceptance policy group" || fixture.MailNickname != "go-sdk-msteams-acceptance-policy" || !fixture.SecurityEnabled || fixture.MailEnabled || fixture.RoleAssignable || !fixture.EmptyMembershipVerified {
		return EmptyPolicyGroup{}, lab.ErrUnresolved
	}
	return fixture, nil
}

func (EmptyPolicyGroup) String() string   { return "EmptyPolicyGroup{redacted}" }
func (EmptyPolicyGroup) GoString() string { return "EmptyPolicyGroup{redacted}" }

// GroupAssignmentSnapshot preserves existing private recovery journal JSON.
type GroupAssignmentSnapshot struct {
	Before           []*assignments.GroupAssignment `json:"before"`
	OwnedPolicyNames []string                       `json:"owned_policy_names"`
}

// GroupAssignmentRecovery restores the bound empty group without deleting a
// foreign assignment. It borrows the caller's SDK and cancellation context.
type GroupAssignmentRecovery struct {
	service    *assignments.Service
	groupID    string
	policyType string
	ownerA     *regexp.Regexp
	label      string
}

var groupPolicyType = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{1,121}Policy$`)
var groupFixtureLabel = regexp.MustCompile(`^group-[a-z][a-z0-9-]{0,63}$`)

// NewGroupAssignmentRecovery accepts the actual PolicyAssignments dependency;
// invalid bindings reject before any HTTP. The exact label binds same-run a/b
// policy names while retaining the old journal format.
func NewGroupAssignmentRecovery(service *assignments.Service, groupID, policyType, label string) (*GroupAssignmentRecovery, error) {
	if service == nil || !DirectoryID.MatchString(groupID) || !groupPolicyType.MatchString(policyType) || !groupFixtureLabel.MatchString(label) {
		return nil, lab.ErrUnresolved
	}
	return &GroupAssignmentRecovery{service: service, groupID: groupID, policyType: policyType, label: label, ownerA: regexp.MustCompile(`^msteams-sdk-[a-z2-7]{26,64}-` + regexp.QuoteMeta(label) + `-a$`)}, nil
}

func (h *GroupAssignmentRecovery) restorePolicies(raw []byte) ([]string, error) {
	// Old [] snapshots prove absence only, never ownership of a present grant.
	if bytes.Equal(bytes.TrimSpace(raw), []byte("[]")) {
		return nil, nil
	}
	var snapshot GroupAssignmentSnapshot
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&snapshot) != nil || d.Decode(new(any)) != io.EOF || snapshot.Before == nil || len(snapshot.Before) != 0 || len(snapshot.OwnedPolicyNames) != 2 {
		return nil, lab.ErrUnresolved
	}
	names := snapshot.OwnedPolicyNames
	if !h.ownerA.MatchString(names[0]) || names[1] != strings.TrimSuffix(names[0], h.label+"-a")+h.label+"-b" {
		return nil, lab.ErrUnresolved
	}
	return names, nil
}

func (*GroupAssignmentRecovery) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}
func (*GroupAssignmentRecovery) Delete(context.Context, lab.Entry) error { return lab.ErrUnresolved }

func (h *GroupAssignmentRecovery) valid(value *assignments.GroupAssignment) bool {
	return value != nil && value.GroupID != nil && strings.EqualFold(*value.GroupID, h.groupID) && value.PolicyType != nil && groupPolicyType.MatchString(*value.PolicyType) && value.PolicyName != nil && strings.TrimSpace(*value.PolicyName) != "" && value.Priority != nil
}

// Absent requires selected typed HTTP404 and a complete, consistent group list.
// A malformed, foreign or ambiguous list cannot authorize deleting a parent.
func (h *GroupAssignmentRecovery) Absent(ctx context.Context) (bool, error) {
	if h == nil || h.service == nil || h.ownerA == nil {
		return false, lab.ErrUnresolved
	}
	current, _, err := h.service.GetGroupById(ctx, h.groupID, h.policyType)
	if !IsHTTP(err, 404) {
		if err != nil {
			return false, err
		}
		if !h.valid(current) || *current.PolicyType != h.policyType {
			return false, lab.ErrUnresolved
		}
		return false, nil
	}
	values, _, err := h.service.ListGroup(ctx, h.groupID)
	if err != nil {
		return false, err
	}
	if values == nil {
		return false, lab.ErrUnresolved
	}
	seen := map[string]bool{}
	for _, value := range values {
		if !h.valid(value) {
			return false, lab.ErrUnresolved
		}
		key := strings.ToLower(*value.PolicyType)
		if seen[key] {
			return false, lab.ErrUnresolved
		}
		seen[key] = true
		if strings.EqualFold(*value.PolicyType, h.policyType) {
			return false, nil
		}
	}
	return true, nil
}

func (h *GroupAssignmentRecovery) Restore(ctx context.Context, entry lab.Entry) error {
	if h == nil || h.service == nil || h.ownerA == nil {
		return lab.ErrUnresolved
	}
	if entry.ResourceID != h.groupID {
		return lab.ErrUnresolved
	}
	names, err := h.restorePolicies(entry.Snapshot)
	if err != nil {
		return err
	}
	current, _, err := h.service.GetGroupById(ctx, h.groupID, h.policyType)
	if IsHTTP(err, 404) {
		return ObserveUntil(ctx, h.Absent)
	}
	if err != nil {
		return err
	}
	if len(names) == 0 || !h.valid(current) || *current.PolicyType != h.policyType || (!SamePolicyName(*current.PolicyName, names[0]) && !SamePolicyName(*current.PolicyName, names[1])) {
		return lab.ErrUnresolved
	}
	if _, _, err := h.service.DeleteGroupById(ctx, h.groupID, h.policyType); err != nil && !IsHTTP(err, 404) {
		return err
	}
	return ObserveUntil(ctx, h.Absent)
}

type groupGuardedPolicyCleanup struct {
	lab.Handler
	assignment *GroupAssignmentRecovery
}

// GuardPolicyCleanup preserves the concrete parent's Resolve/Restore behavior,
// but blocks its Delete on any unresolved assignment or uncertain absence.
func (h *GroupAssignmentRecovery) GuardPolicyCleanup(parent lab.Handler) lab.Handler {
	return groupGuardedPolicyCleanup{Handler: parent, assignment: h}
}
func (h groupGuardedPolicyCleanup) Delete(ctx context.Context, entry lab.Entry) error {
	absent, err := h.assignment.Absent(ctx)
	if err != nil {
		return err
	}
	if !absent || h.Handler == nil {
		return lab.ErrUnresolved
	}
	return h.Handler.Delete(ctx, entry)
}

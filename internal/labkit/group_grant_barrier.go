package labkit

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
)

var groupBarrierKind = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

type GroupGrantBarrier struct {
	service                 *assignments.Service
	group                   string
	recovery                *GroupAssignmentRecovery
	policyType, label, kind string
	fixture                 *regexp.Regexp
}

// NewGroupGrantBarrier binds one native grant intent to its concrete family's
// private journal names and shared restore handler. It performs no I/O.
func NewGroupGrantBarrier(service *assignments.Service, group, policyType, label, kind string, recovery *GroupAssignmentRecovery) *GroupGrantBarrier {
	return &GroupGrantBarrier{service: service, group: group, recovery: recovery, policyType: policyType, label: label, kind: kind, fixture: regexp.MustCompile(`^msteams-sdk-[a-z2-7]{26,64}-` + regexp.QuoteMeta(label) + `-barrier$`)}
}

func (h GroupGrantBarrier) policies(entry lab.Entry) ([]string, error) {
	if h.service == nil || h.recovery == nil || !DirectoryID.MatchString(h.group) || !groupPolicyType.MatchString(h.policyType) || !groupFixtureLabel.MatchString(h.label) || !groupBarrierKind.MatchString(h.kind) || h.fixture == nil || h.recovery.service != h.service || h.recovery.groupID != h.group || h.recovery.policyType != h.policyType || h.recovery.label != h.label || entry.Kind != h.kind || entry.Action != "delete" || !h.fixture.MatchString(entry.Fixture) {
		return nil, lab.ErrUnresolved
	}
	prefix := strings.TrimSuffix(entry.Fixture, h.label+"-barrier")
	return []string{prefix + h.label + "-a", prefix + h.label + "-b"}, nil
}

func (h GroupGrantBarrier) Resolve(ctx context.Context, entry lab.Entry) (string, error) {
	names, err := h.policies(entry)
	if err != nil {
		return "", err
	}
	selected, _, err := h.service.GetGroupById(ctx, h.group, h.policyType)
	if err != nil {
		return "", errors.Join(lab.ErrUnresolved, err)
	}
	owned := func(value *assignments.GroupAssignment) bool {
		return value != nil && value.GroupID != nil && strings.EqualFold(*value.GroupID, h.group) && value.PolicyType != nil && *value.PolicyType == h.policyType && value.PolicyName != nil && SamePolicyName(*value.PolicyName, names[0]) && value.Priority != nil && *value.Priority == 1
	}
	if !owned(selected) {
		return "", lab.ErrUnresolved
	}
	values, _, err := h.service.ListGroup(ctx, h.group)
	if err != nil {
		return "", errors.Join(lab.ErrUnresolved, err)
	}
	if len(values) != 1 || !owned(values[0]) || !SameResponseFields(selected.RawFields, values[0].RawFields) {
		return "", lab.ErrUnresolved
	}
	return h.group, nil
}

func (h GroupGrantBarrier) Delete(ctx context.Context, entry lab.Entry) error {
	names, err := h.policies(entry)
	if err != nil {
		return err
	}
	if entry.ResourceID != h.group {
		return lab.ErrUnresolved
	}
	snapshot, err := json.Marshal(GroupAssignmentSnapshot{Before: []*assignments.GroupAssignment{}, OwnedPolicyNames: names})
	if err != nil {
		return lab.ErrUnresolved
	}
	return h.recovery.Restore(ctx, lab.Entry{ResourceID: h.group, Snapshot: snapshot})
}
func (GroupGrantBarrier) Restore(context.Context, lab.Entry) error { return lab.ErrUnresolved }

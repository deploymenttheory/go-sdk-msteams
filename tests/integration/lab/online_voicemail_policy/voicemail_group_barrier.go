package onlinevoicemailpolicyacc

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const voicemailGrantBarrierKind = "voicemail-grant-barrier"

var voicemailBarrierFixture = regexp.MustCompile(`^msteams-sdk-[a-z2-7]{26,64}-group-voicemail-barrier$`)

type voicemailGrantBarrier struct {
	service  *assignments.Service
	group    string
	recovery *labkit.GroupAssignmentRecovery
}

func newVoicemailGrantBarrier(sdk *msteams.Client, group string, recovery *labkit.GroupAssignmentRecovery) voicemailGrantBarrier {
	return voicemailGrantBarrier{service: sdk.TeamsAdminAPI.PolicyAssignments, group: group, recovery: recovery}
}

func (h voicemailGrantBarrier) policies(entry lab.Entry) ([]string, error) {
	if h.service == nil || h.recovery == nil || !labkit.DirectoryID.MatchString(h.group) || entry.Kind != voicemailGrantBarrierKind || entry.Action != "delete" || !voicemailBarrierFixture.MatchString(entry.Fixture) {
		return nil, lab.ErrUnresolved
	}
	prefix := strings.TrimSuffix(entry.Fixture, "group-voicemail-barrier")
	return []string{prefix + "group-voicemail-a", prefix + "group-voicemail-b"}, nil
}

func (h voicemailGrantBarrier) Resolve(ctx context.Context, entry lab.Entry) (string, error) {
	names, err := h.policies(entry)
	if err != nil {
		return "", err
	}
	selected, _, err := h.service.GetGroup(ctx, h.group, "OnlineVoicemailPolicy")
	if err != nil {
		return "", errors.Join(lab.ErrUnresolved, err)
	}
	owned := func(value *assignments.GroupAssignment) bool {
		return value != nil && value.GroupID != nil && strings.EqualFold(*value.GroupID, h.group) && value.PolicyType != nil && *value.PolicyType == "OnlineVoicemailPolicy" && value.PolicyName != nil && labkit.SamePolicyName(*value.PolicyName, names[0]) && value.Priority != nil && *value.Priority == 1
	}
	if !owned(selected) {
		return "", lab.ErrUnresolved
	}
	values, _, err := h.service.ListGroup(ctx, h.group)
	if err != nil {
		return "", errors.Join(lab.ErrUnresolved, err)
	}
	if len(values) != 1 || !owned(values[0]) || !labkit.SameResponseFields(selected.RawFields, values[0].RawFields) {
		return "", lab.ErrUnresolved
	}
	return h.group, nil
}

func (h voicemailGrantBarrier) Delete(ctx context.Context, entry lab.Entry) error {
	names, err := h.policies(entry)
	if err != nil {
		return err
	}
	if entry.ResourceID != h.group {
		return lab.ErrUnresolved
	}
	snapshot, err := json.Marshal(labkit.GroupAssignmentSnapshot{Before: []*assignments.GroupAssignment{}, OwnedPolicyNames: names})
	if err != nil {
		return lab.ErrUnresolved
	}
	return h.recovery.Restore(ctx, lab.Entry{ResourceID: h.group, Snapshot: snapshot})
}
func (voicemailGrantBarrier) Restore(context.Context, lab.Entry) error { return lab.ErrUnresolved }

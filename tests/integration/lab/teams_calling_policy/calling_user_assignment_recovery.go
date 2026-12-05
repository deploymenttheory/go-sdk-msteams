package teamscallingpolicyacc

import (
	"context"
	"net/http"
	"regexp"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type callingUserAssignmentSnapshot struct {
	Before          []*assignments.EffectivePolicy `json:"before"`
	UserID          string                         `json:"user_id"`
	OwnedPolicyName string                         `json:"owned_policy_name"`
}

var ownedCallingUserPolicy = regexp.MustCompile(`^msteams-sdk-[a-z2-7]{26,64}-calling-user-policy$`)

type callingUserAssignmentCleanup struct {
	sdk    *msteams.Client
	userID string
}

func (callingUserAssignmentCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}
func (callingUserAssignmentCleanup) Delete(context.Context, lab.Entry) error {
	return lab.ErrUnresolved
}

func (h callingUserAssignmentCleanup) read(ctx context.Context) ([]*assignments.EffectivePolicy, error) {
	if !labkit.DirectoryID.MatchString(h.userID) || h.sdk == nil || h.sdk.TeamsAdminAPI == nil || h.sdk.TeamsAdminAPI.PolicyAssignments == nil {
		return nil, lab.ErrUnresolved
	}
	values, _, err := h.sdk.TeamsAdminAPI.PolicyAssignments.GetUser(ctx, h.userID, "TeamsCallingPolicy")
	if err != nil {
		return nil, err
	}
	if _, err := projectCallingUserBaseline(values); err != nil {
		return nil, lab.ErrUnresolved
	}
	return values, nil
}

// Authority is the bound endpoint, exact family and sole Direct source naming the
// exact journal-owned policy. Optional source type/reference are opaque getters.
func ownedCallingUserAssignment(values []*assignments.EffectivePolicy, name string) bool {
	if !ownedCallingUserPolicy.MatchString(name) || len(values) != 1 {
		return false
	}
	projected, err := projectCallingUserBaseline(values)
	if err != nil || len(projected) != 1 {
		return false
	}
	value := projected[0]
	return value.PolicyName != nil && labkit.SamePolicyName(*value.PolicyName, name) && len(value.Sources) == 1 && value.Sources[0].AssignmentType != nil && *value.Sources[0].AssignmentType == "Direct" && value.Sources[0].PolicyName != nil && labkit.SamePolicyName(*value.Sources[0].PolicyName, name)
}

func (h callingUserAssignmentCleanup) absent(ctx context.Context) (bool, error) {
	values, err := h.read(ctx)
	if err != nil {
		return false, err
	}
	if len(values) != 0 {
		return false, lab.ErrUnresolved
	}
	return true, nil
}

func (h callingUserAssignmentCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	if entry.ResourceID != h.userID || !labkit.DirectoryID.MatchString(h.userID) {
		return lab.ErrUnresolved
	}
	var snapshot callingUserAssignmentSnapshot
	if !callingRequiredObject(entry.Snapshot, &snapshot, "before", "user_id", "owned_policy_name") || snapshot.Before == nil || len(snapshot.Before) != 0 || snapshot.UserID != h.userID || !ownedCallingUserPolicy.MatchString(snapshot.OwnedPolicyName) {
		return lab.ErrUnresolved
	}
	current, err := h.read(ctx)
	if err != nil {
		return err
	}
	if len(current) == 0 {
		return labkit.ObserveUntil(ctx, h.absent)
	}
	if !ownedCallingUserAssignment(current, snapshot.OwnedPolicyName) {
		return lab.ErrUnresolved
	}
	_, response, err := h.sdk.TeamsAdminAPI.TeamsCallingPolicies.AssignUser(ctx, h.userID, nil)
	if err != nil {
		return err
	}
	if response == nil || response.Request == nil || response.Request.Method != http.MethodPatch || response.StatusCode() < 200 || response.StatusCode() >= 300 {
		return lab.ErrUnresolved
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		values, err := h.read(ctx)
		if err != nil {
			return false, err
		}
		if len(values) == 0 {
			return true, nil
		}
		if !ownedCallingUserAssignment(values, snapshot.OwnedPolicyName) {
			return false, lab.ErrUnresolved
		}
		return false, nil
	})
}

// Recovery continues other entries after a failed restore. Never delete the
// policy while the bound user's original empty assignment is still unverified.
type callingUserOwnedPolicyCleanup struct {
	callingPolicyCleanup
	assignment callingUserAssignmentCleanup
}

func (h callingUserOwnedPolicyCleanup) Delete(ctx context.Context, entry lab.Entry) error {
	absent, err := h.assignment.absent(ctx)
	if err != nil {
		return err
	}
	if !absent {
		return lab.ErrUnresolved
	}
	return h.callingPolicyCleanup.Delete(ctx, entry)
}

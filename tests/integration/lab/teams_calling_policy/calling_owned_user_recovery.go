package teamscallingpolicyacc

import (
	"context"
	"net/http"
	"regexp"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	assignments "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy_assignments"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

type callingOwnedUserSnapshot struct {
	Before  []*assignments.EffectivePolicy `json:"before"`
	UserID  string                         `json:"user_id"`
	PolicyA string                         `json:"policy_a"`
	PolicyB string                         `json:"policy_b"`
}

var ownedCallingBaselinePolicy = regexp.MustCompile(`^(msteams-sdk-[a-z2-7]{26,64})-calling-baseline-([ab])$`)

func callingOwnedPair(a, b string) bool {
	x, y := ownedCallingBaselinePolicy.FindStringSubmatch(a), ownedCallingBaselinePolicy.FindStringSubmatch(b)
	return len(x) == 3 && len(y) == 3 && x[1] == y[1] && x[2] == "a" && y[2] == "b"
}

func ownedCallingBaselineAssignment(values []*assignments.EffectivePolicy, name string) bool {
	if !ownedCallingBaselinePolicy.MatchString(name) {
		return false
	}
	projection, err := projectCallingUserBaseline(values)
	if err != nil || len(projection) != 1 {
		return false
	}
	p := projection[0]
	return p.PolicyName != nil && labkit.SamePolicyName(*p.PolicyName, name) && len(p.Sources) == 1 && p.Sources[0].AssignmentType != nil && *p.Sources[0].AssignmentType == "Direct" && p.Sources[0].PolicyName != nil && labkit.SamePolicyName(*p.Sources[0].PolicyName, name)
}

// One durable outer intent always returns to the actual empty original. A is
// only a same-run fixture seed, never an inherited or pre-existing assignment.
type callingOwnedUserCleanup struct{ callingUserAssignmentCleanup }

func (h callingOwnedUserCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	var snapshot callingOwnedUserSnapshot
	if entry.ResourceID != h.userID || !callingRequiredObject(entry.Snapshot, &snapshot, "before", "user_id", "policy_a", "policy_b") || snapshot.Before == nil || len(snapshot.Before) != 0 || snapshot.UserID != h.userID || !callingOwnedPair(snapshot.PolicyA, snapshot.PolicyB) {
		return lab.ErrUnresolved
	}
	current, err := h.read(ctx)
	if err != nil {
		return err
	}
	if len(current) == 0 {
		return labkit.ObserveUntil(ctx, h.absent)
	}
	if !ownedCallingBaselineAssignment(current, snapshot.PolicyA) && !ownedCallingBaselineAssignment(current, snapshot.PolicyB) {
		return lab.ErrUnresolved
	}
	if err := h.grant(ctx, nil); err != nil {
		return err
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		values, err := h.read(ctx)
		if err != nil {
			return false, err
		}
		if len(values) == 0 {
			return true, nil
		}
		if !ownedCallingBaselineAssignment(values, snapshot.PolicyA) && !ownedCallingBaselineAssignment(values, snapshot.PolicyB) {
			return false, lab.ErrUnresolved
		}
		return false, nil
	})
}

func (h callingOwnedUserCleanup) grant(ctx context.Context, name *string) error {
	_, response, err := h.sdk.TeamsAdminAPI.TeamsCallingPolicies.AssignUser(ctx, h.userID, name)
	if err != nil {
		return err
	}
	if response == nil || response.Request == nil || response.Request.Method != http.MethodPatch || response.StatusCode() < 200 || response.StatusCode() >= 300 {
		return lab.ErrUnresolved
	}
	return nil
}

// This is the actual native B -> A operation. It deliberately refuses an A or
// empty observation after an ambiguous B submission: neither proves B qualified.
func (h callingOwnedUserCleanup) restoreOwnedBaseline(ctx context.Context, a, b string, baseline []*assignments.EffectivePolicy) error {
	if !callingOwnedPair(a, b) || !ownedCallingBaselineAssignment(baseline, a) {
		return lab.ErrUnresolved
	}
	current, err := h.read(ctx)
	if err != nil {
		return err
	}
	if !ownedCallingBaselineAssignment(current, b) {
		return lab.ErrUnresolved
	}
	if err := h.grant(ctx, &a); err != nil {
		return err
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		values, err := h.read(ctx)
		if err != nil {
			return false, err
		}
		if ownedCallingBaselineAssignment(values, a) {
			return true, nil
		}
		if !ownedCallingBaselineAssignment(values, b) {
			return false, lab.ErrUnresolved
		}
		return false, nil
	})
}

type callingOwnedUserPolicyCleanup struct{ callingUserOwnedPolicyCleanup }

func (h callingOwnedUserPolicyCleanup) Resolve(ctx context.Context, entry lab.Entry) (string, error) {
	if !ownedCallingBaselinePolicy.MatchString(entry.Fixture) {
		return "", lab.ErrUnresolved
	}
	return h.callingPolicyCleanup.Resolve(ctx, entry)
}

func (h callingOwnedUserPolicyCleanup) Delete(ctx context.Context, entry lab.Entry) error {
	if !ownedCallingBaselinePolicy.MatchString(entry.Fixture) {
		return lab.ErrUnresolved
	}
	return h.callingUserOwnedPolicyCleanup.Delete(ctx, entry)
}

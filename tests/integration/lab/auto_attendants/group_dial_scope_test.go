package autoattendantsacc

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	aa "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// groupDialScopeMatches checks only the bound IDs and nullable type returned by
// both builders. Type is an observation, not an invented enum or voice claim.
func groupDialScopeMatches(scope *aa.DialScope, groupID string, observed map[string]json.RawMessage) bool {
	if !labkit.DirectoryID.MatchString(groupID) || scope == nil || scope.GroupDialScope == nil || len(scope.GroupDialScope.GroupIDs) != 1 || !strings.EqualFold(scope.GroupDialScope.GroupIDs[0], groupID) {
		return false
	}
	var kind *string
	var groups []string
	if json.Unmarshal(observed["type"], &kind) != nil || json.Unmarshal(observed["group_ids"], &groups) != nil || len(groups) != 1 || !strings.EqualFold(groups[0], groupID) {
		return false
	}
	return (scope.Type == nil && kind == nil) || (scope.Type != nil && kind != nil && *scope.Type == *kind)
}

// TestAccAutoAttendantGroupDialScopeDraft validates a draft for the existing
// tenant-bound empty group. Neither builder persists an attendant or changes
// group membership, policy assignment, resource accounts or voice settings.
func TestAccAutoAttendantGroupDialScopeDraft(t *testing.T) {
	cfg := labkit.ReadOnlyEnabled(t)
	if !labkit.OracleEnabled(t) {
		t.Fatal("group dial scope draft requires the pinned PowerShell oracle")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	fixture, err := labkit.ReadEmptyPolicyGroup(os.Getenv("MSTEAMS_LAB_GROUP_FIXTURE_FILE"), binding)
	if err != nil {
		t.Fatal("dial scope group ownership or tenant binding differs")
	}
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	scope, response, err := sdk.TeamsAdminAPI.AutoAttendants.DraftGroupDialScope(ctx, []string{fixture.GroupID})
	if err != nil || response == nil || response.StatusCode() != 200 {
		t.Fatal("bound group dial scope draft failed")
	}
	observed := oracleRun(t, ctx, "MSTEAMS_LAB_AUTO_ATTENDANT_MODE=group-dial-scope",
		"MSTEAMS_LAB_AUTO_ATTENDANT_GROUP_ID="+fixture.GroupID,
		"MSTEAMS_LAB_AUTO_ATTENDANT_GROUP_TENANT="+fixture.TenantID)
	if !groupDialScopeMatches(scope, fixture.GroupID, observed) {
		t.Fatal("PowerShell and Go bound group dial scope drafts differ")
	}
	t.Log("bound group dial scope draft: passed")
	t.Log("PowerShell 8.1.0 / Go group dial scope draft parity: passed")
}

func TestUnitGroupDialScopeProjectionRejectsUnboundOrIncompleteValues(t *testing.T) {
	group := "00000000-0000-4000-8000-000000000001"
	other := "00000000-0000-4000-8000-000000000002"
	kind := "authored-type"
	scope := func(ids ...string) *aa.DialScope {
		return &aa.DialScope{Type: &kind, GroupDialScope: &aa.GroupDialScope{GroupIDs: ids}}
	}
	observed := func(kind, groups string) map[string]json.RawMessage {
		return map[string]json.RawMessage{"type": json.RawMessage(kind), "group_ids": json.RawMessage(groups)}
	}
	valid := observed(`"authored-type"`, `["`+group+`"]`)
	if !groupDialScopeMatches(scope(group), group, valid) {
		t.Fatal("bound group projection did not match")
	}
	for name, value := range map[string]*aa.DialScope{
		"nil": nil, "missing-nested-scope": {}, "missing-group": scope(),
		"foreign-group": scope(other), "duplicate-group": scope(group, group),
	} {
		t.Run(name, func(t *testing.T) {
			if groupDialScopeMatches(value, group, valid) {
				t.Fatal("incomplete or unbound SDK projection accepted")
			}
		})
	}
	for name, value := range map[string]map[string]json.RawMessage{
		"missing": {}, "null-groups": observed(`"authored-type"`, `null`),
		"wrong-groups-type": observed(`"authored-type"`, `{}`),
		"foreign":           observed(`"authored-type"`, `["`+other+`"]`),
		"duplicate":         observed(`"authored-type"`, `["`+group+`","`+group+`"]`),
		"wrong-type":        observed(`{}`, `["`+group+`"]`),
		"different-type":    observed(`"different"`, `["`+group+`"]`),
		"null-type":         observed(`null`, `["`+group+`"]`),
	} {
		t.Run(name, func(t *testing.T) {
			if groupDialScopeMatches(scope(group), group, value) {
				t.Fatal("incomplete or different oracle projection accepted")
			}
		})
	}
	nullable := scope(group)
	nullable.Type = nil
	if !groupDialScopeMatches(nullable, group, observed(`null`, `["`+group+`"]`)) || groupDialScopeMatches(nullable, group, map[string]json.RawMessage{"group_ids": valid["group_ids"]}) {
		t.Fatal("nullable type was confused with a missing projection")
	}
}

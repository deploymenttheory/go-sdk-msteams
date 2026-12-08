package graphacc

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func comparePowerShellTeam(t *testing.T, ctx context.Context, backing *group.Group, value *team.Team, fixture, owner string) {
	t.Helper()
	if !labkit.OracleEnabled(t) {
		return
	}
	if backing == nil || value == nil || backing.ID != value.ID {
		t.Fatal("matching native group and team resources required before PowerShell comparison")
	}
	want := labkit.TeamOracleProjection{ID: value.ID, DisplayName: backing.DisplayName, Description: backing.Description, Alias: backing.MailNickname,
		Classification: backing.Classification, Archived: value.IsArchived}
	if backing.Visibility != nil {
		text := strings.ToLower(string(*backing.Visibility))
		want.Visibility = &text
	}
	if value.FunSettings != nil {
		want.AllowGiphy = value.FunSettings.AllowGiphy
	}
	observed := labkit.RunTeamOracle(t, ctx, labkit.TeamOracleRequest{Kind: "team", ID: value.ID, Fixture: fixture, Owner: owner})
	for _, actual := range []*labkit.TeamOracleProjection{observed.Team, observed.Tenant, observed.User} {
		actual.ID = strings.ToLower(actual.ID)
		want.ID = strings.ToLower(want.ID)
		if actual.Visibility != nil {
			text := strings.ToLower(*actual.Visibility)
			actual.Visibility = &text
		}
		if !reflect.DeepEqual(*actual, want) {
			t.Fatal("PowerShell and Go selected team identity/list fields differ")
		}
	}
	t.Log("PowerShell 8.1.0 / Go selected team identity and list observations: passed")
}

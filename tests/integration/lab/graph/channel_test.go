package graphacc

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/channel"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/group"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team"
	teamoperation "github.com/deploymenttheory/go-sdk-msteams/msteams/graph_api/team_operation"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
	"github.com/go-resty/resty/v2"
)

// TestAccChannelCRUD changes only channels in its own newly journalled team.
// The shared lifecycle recovery handler positively verifies and deletes that
// parent team/group, including child channels after an interrupted run.
func TestAccChannelCRUD(t *testing.T) {
	cfg := lifecycleLabConfig(t) // All three opt-ins precede any credential read.
	sdk, binding, _ := labkit.SDKClient(t)
	owner, err := loadLifecycleOwner(os.Getenv("MSTEAMS_LAB_TEAM_OWNER_FILE"), binding)
	if err != nil {
		t.Fatal("explicit private same-tenant owner fixture is required")
	}
	journal, fixture, intent := lifecycleJournal(t, cfg, sdk, binding, "team")
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	request, err := group.NewMicrosoft365Group(fixture, fixture)
	if err != nil {
		t.Fatal("parent group input invalid")
	}
	request.OwnerIDs, request.MemberIDs = []string{owner.UserID}, []string{owner.UserID}
	created, _, err := sdk.GraphAPI.Groups.Create(ctx, request)
	if created != nil && lifecycleDirectoryID.MatchString(created.ID) {
		if err := journal.Applied(intent, created.ID); err != nil {
			t.Fatal("parent group identity could not be journalled; retain journal")
		}
	}
	if err != nil || created == nil || !lifecycleDirectoryID.MatchString(created.ID) {
		t.Fatal("owned parent group creation failed; retain journal")
	}
	for attempt := 0; ; attempt++ {
		_, _, err := sdk.GraphAPI.Teams.CreateFromGroup(ctx, created.ID, team.Settings{})
		if err == nil {
			break
		}
		if !labkit.IsHTTP(err, http.StatusNotFound) || attempt == 2 {
			t.Fatal("parent group teamification failed; retain journal")
		}
		timer := time.NewTimer(10 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			t.Fatal("parent group replication timed out; retain journal")
		case <-timer.C:
		}
	}
	for _, kind := range []channel.MembershipType{channel.Standard, channel.Private, channel.Shared} {
		t.Run(string(kind), func(t *testing.T) {
			stage, stop := context.WithTimeout(t.Context(), cfg.Timeout)
			defer stop()
			name, description := "SDK "+string(kind), "SDK channel smoke fixture"
			request := channel.CreateRequest{DisplayName: name, Description: &description, MembershipType: kind}
			if kind != channel.Standard {
				request.OwnerUserID = &owner.UserID
			}
			result, _, err := sdk.GraphAPI.Channels.Create(stage, created.ID, request)
			if err != nil || result == nil {
				t.Fatal("channel creation failed; parent journal retains cleanup ownership")
			}
			value := result.Channel
			if kind == channel.Shared {
				if result.Receipt == nil || result.Channel != nil {
					t.Fatal("shared channel did not return an operation receipt")
				}
				operation, err := observeOperation(stage, func(ctx context.Context) (*teamoperation.Operation, *resty.Response, error) {
					return sdk.GraphAPI.TeamOperations.GetById(ctx, result.Receipt.TeamID, result.Receipt.OperationID)
				})
				if err != nil || operation == nil || operation.TargetResourceID == nil || *operation.TargetResourceID == "" {
					t.Fatal("shared channel operation did not return a completed resource identity")
				}
				value, _, err = sdk.GraphAPI.Channels.GetById(stage, created.ID, *operation.TargetResourceID, channel.ReadOptions{})
				if err != nil {
					t.Fatal("completed shared channel could not be read")
				}
			}
			if value == nil || value.ID == "" {
				t.Fatal("channel identity was not returned")
			}
			read, _, err := sdk.GraphAPI.Channels.GetById(stage, created.ID, value.ID, channel.ReadOptions{IncludeUnknownEnumMembers: true})
			if err != nil || read.DisplayName == nil || *read.DisplayName != name || read.MembershipType == nil || *read.MembershipType != kind {
				t.Fatal("channel creation readback differed")
			}
			changedName, empty := name+" renamed", ""
			if _, err := sdk.GraphAPI.Channels.UpdateById(stage, created.ID, value.ID, channel.UpdateRequest{DisplayName: &changedName, Description: &empty}); err != nil {
				t.Fatal("channel update failed")
			}
			read, _, err = sdk.GraphAPI.Channels.GetById(stage, created.ID, value.ID, channel.ReadOptions{})
			if err != nil || read.DisplayName == nil || *read.DisplayName != changedName || read.Description == nil || *read.Description != "" {
				t.Fatal("channel update readback differed")
			}
			if _, err := sdk.GraphAPI.Channels.ListAll(stage, created.ID, channel.ListOptions{Collection: channel.All}, client.PagingOptions{MaxPages: 16}); err != nil {
				t.Fatal("complete all-channel listing failed")
			}
			if _, err := sdk.GraphAPI.Channels.ListIncomingAll(stage, created.ID, channel.ReadOptions{}, client.PagingOptions{MaxPages: 16}); err != nil {
				t.Fatal("complete incoming-channel listing failed")
			}
			if _, err := sdk.GraphAPI.Channels.DeleteById(stage, created.ID, value.ID); err != nil {
				t.Fatal("channel deletion failed")
			}
			_, _, err = sdk.GraphAPI.Channels.GetById(stage, created.ID, value.ID, channel.ReadOptions{})
			var apiErr *client.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
				t.Fatal("channel deletion was not confirmed by a typed 404")
			}
		})
	}
	t.Log("owned channel smoke scenarios completed; PowerShell comparison, external sharing and cloud qualification remain separate")
}

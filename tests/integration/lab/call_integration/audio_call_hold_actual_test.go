package callintegration

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"os"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	audio "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/audio_prompts"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	hold "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_call_hold_policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// These eight unchanged responses come from privacy-fixed tenant run47422468352
// at5a9b612643c70a0ac9684df2805d666decf2125a. The manifest's exact hashes were
// checked before import. Reopened journal dependency cases remain separate tests.
func TestUnitAudioCallHoldReplaysVerifiedTenantResponses(t *testing.T) {
	t.Parallel()
	read := func(service, name string) []byte {
		t.Helper()
		//nolint:gosec // G304: fixed repository fixture paths supplied only by this test.
		raw, err := os.ReadFile(labkit.Root + "/msteams/teams_admin_api/" + service + "/testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	imported := read("audio_prompts", "audio_hold_import_201.json")
	got := read("audio_prompts", "audio_hold_get.json")
	deleted := read("audio_prompts", "audio_hold_deleted_get.json")
	created := read("teams_call_hold_policy", "audio_hold_created_get.json")
	updated := read("teams_call_hold_policy", "audio_hold_updated_get.json")
	createReceipt := read("teams_call_hold_policy", "audio_hold_create_201.body")
	updateReceipt := read("teams_call_hold_policy", "audio_hold_update_204.body")
	absent := read("teams_call_hold_policy", "audio_hold_deleted_get_404.json")
	var file audio.AudioFile
	var original, changed hold.Policy
	if json.Unmarshal(imported, &file) != nil || file.ID == nil || file.OriginalFilename == nil || json.Unmarshal(created, &original) != nil || original.Identity == nil || original.Description == nil || json.Unmarshal(updated, &changed) != nil || changed.Description == nil {
		t.Fatal("incomplete verified composition fixtures")
	}
	const reservedID = "00000000000040008000000000000001"
	if *file.ID != reservedID || original.AudioFileID == nil || *original.AudioFileID != reservedID || changed.AudioFileID == nil || *changed.AudioFileID != reservedID || *original.Description != "SDK lab non-default initial description" || *changed.Description != "SDK lab non-default updated description" {
		t.Fatal("actual fixture identity or description transition lost")
	}
	identity := *original.Identity
	item := holdPath + "/configuration/" + url.PathEscape(identity)
	upload, _ := json.Marshal(map[string]string{"ApplicationId": audio.TenantGlobal, "OriginalFilename": *file.OriginalFilename, "Content": base64.StdEncoding.EncodeToString(labkit.SilentWAV())})
	createBody, _ := json.Marshal(map[string]string{"Identity": identity, "Description": *original.Description, "AudioFileId": reservedID})
	updateBody, _ := json.Marshal(map[string]string{"Identity": identity, "Description": *changed.Description})
	audioPath := "/Teams.MediaStorage/audiofile/TenantGlobal/" + reservedID
	run(t, "verified-audio-call-hold", []testutil.Exchange{
		exchange("POST", "/Teams.MediaStorage/audiofile", "Import-CsOnlineAudioFile", string(upload), 201, string(imported)),
		exchange("GET", audioPath, "Get-CsOnlineAudioFile", "", 200, string(got)),
		holdExchange("POST", holdPath, "New-CsTeamsCallHoldPolicy", string(createBody), 201, string(createReceipt)),
		holdExchange("GET", item, "Get-CsTeamsCallHoldPolicy", "", 200, string(created)),
		holdExchange("GET", item, "Set-CsTeamsCallHoldPolicy", "", 200, string(created)),
		holdExchange("PATCH", item, "Set-CsTeamsCallHoldPolicy", string(updateBody), 204, string(updateReceipt)),
		holdExchange("GET", item, "Get-CsTeamsCallHoldPolicy", "", 200, string(updated)),
		holdExchange("GET", item, "Get-CsTeamsCallHoldPolicy", "", 404, string(absent)),
		exchange("GET", audioPath, "Get-CsOnlineAudioFile", "", 200, string(deleted)),
	}, func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		files, policies := sdk.TeamsAdminAPI.AudioFiles, sdk.TeamsAdminAPI.TeamsCallHoldPolicies
		upload, response, err := files.Create(ctx, audio.ImportRequest{ApplicationID: audio.TenantGlobal, FileName: *file.OriginalFilename, Content: labkit.SilentWAV()})
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if upload == nil || upload.ID == nil || *upload.ID != reservedID || response == nil || response.StatusCode() != 201 || upload.MarkedForDeletion() {
			t.Fatal("actual upload receipt lost")
		}
		reread, _, err := files.GetByID(ctx, audio.TenantGlobal, *upload.ID, nil)
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if reread.ID == nil || *reread.ID != *upload.ID || reread.MarkedForDeletion() {
			t.Fatal("actual independent audio read lost ID")
		}
		receipt, response, err := policies.CreateByIdentity(ctx, identity, hold.CreateRequest{Settings: hold.Settings{Description: policy.Set(*original.Description), AudioFileID: policy.Set(*reread.ID)}})
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if receipt != nil || response == nil || response.StatusCode() != 201 || len(response.Body()) != 0 {
			t.Fatal("actual empty create receipt changed")
		}
		before, _, err := policies.GetByIdentity(ctx, identity)
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if before.AudioFileID == nil || *before.AudioFileID != *upload.ID || !reflect.DeepEqual(before.Description, original.Description) {
			t.Fatal("actual policy create/read lost audio or description")
		}
		result, response, err := policies.UpdateByIdentity(ctx, identity, hold.UpdateRequest{Settings: hold.Settings{Description: policy.Set(*changed.Description)}})
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if result == nil || !result.PatchInvoked || !result.HTTPAccepted || response == nil || response.StatusCode() != 204 || len(response.Body()) != 0 {
			t.Fatal("actual empty update receipt changed")
		}
		after, _, err := policies.GetByIdentity(ctx, identity)
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if !reflect.DeepEqual(after.AudioFileID, before.AudioFileID) || !reflect.DeepEqual(after.StreamingSourceURL, before.StreamingSourceURL) || !reflect.DeepEqual(after.StreamingSourceAuthType, before.StreamingSourceAuthType) || !reflect.DeepEqual(after.Description, changed.Description) || reflect.DeepEqual(after.Description, before.Description) {
			t.Fatal("actual sparse update lost field preservation or description transition")
		}
		_, response, err = policies.GetByIdentity(ctx, identity)
		if !labkit.IsHTTP(err, 404) || response == nil || response.StatusCode() != 404 {
			t.Fatal("actual policy absence receipt lost")
		}
		removed, _, err := files.GetByID(ctx, audio.TenantGlobal, *upload.ID, nil)
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if removed.ID == nil || *removed.ID != *upload.ID || !removed.MarkedForDeletion() {
			t.Fatal("actual audio soft-deletion transition lost")
		}
		return testutil.Observation{}
	})
}

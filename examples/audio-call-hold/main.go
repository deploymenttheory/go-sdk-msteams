// Command audio-call-hold prints a typed composition using synthetic local data.
// It does not sign in, upload, create a policy, or assign anything. A writer must
// journal the upload before import and persist the policy's dependency on audio
// before create; unknown policy state must prevent audio cleanup. The runnable
// tenant version with that recovery behavior is TestAccAudioCallHoldComposition.
package main

import (
	"encoding/json"
	"fmt"
	"log"

	audio "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/audio_prompts"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	hold "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_call_hold_policy"
)

func main() {
	// Use the actual ID returned by AudioFiles.Create, never a filename or a file
	// imported for OrgAutoAttendant/HuntGroup. This local ID is illustrative only.
	file := audio.AudioFile{ID: new("0123456789abcdef0123456789abcdef"), ApplicationID: new(audio.TenantGlobal)}
	input := hold.CreateRequest{Settings: hold.Settings{
		Description: policy.Set("Owned unassigned CallHold policy"),
		AudioFileID: policy.Set(*file.ID),
	}}
	raw, err := json.Marshal(input.Settings)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(raw))
	// After journaled create/read, update with Description alone. Preserve the
	// audio ID and streaming settings, then prove policy absence before deleting
	// audio. Never clear or overwrite a default/user/group assignment for this flow.
}

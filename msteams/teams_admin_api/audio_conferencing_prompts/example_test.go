package audioconferencingprompts_test

import (
	"fmt"

	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/audio_conferencing_prompts"
)

func ExampleNewPrompt() {
	prompt, err := resource.NewPrompt("11111111-1111-1111-1111-111111111111", "FutureType", "xx-future")
	if err != nil {
		return
	}
	fmt.Println(*prompt.Type)
	// Output: FutureType
}

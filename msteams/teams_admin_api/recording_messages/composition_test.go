package recordingmessages_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/recording_messages"
)

func TestUnitRecordingLocalBuilderHasNoCredentialsOrHTTP(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "local-localization-builder", Want: testutil.Expected{JSON: json.RawMessage(`{"Identity":null,"Language":"Future-Language","InitiatorImplicit":null,"ParticipantImplicit":null,"InitiatorExplicit":null,"ParticipantExplicitRequested":null,"ParticipantExplicitProvided":null,"AgreementDialogue":null}`)}, Invoke: func(_ context.Context, _ *msteams.Client) testutil.Observation {
		v, e := resource.NewLocalization(resource.LocalizationInput{Language: "Future-Language"})
		return testutil.Observation{Value: v, Err: e}
	}})
}

func TestUnitRecordingLocalBuilderOwnsTextAndRequiresLanguage(t *testing.T) {
	t.Parallel()
	text := "fixture-original"
	value, err := resource.NewLocalization(resource.LocalizationInput{Language: "Future-Language", InitiatorImplicit: &text})
	if err != nil {
		t.Fatal(err)
	}
	text = "changed"
	if value.InitiatorImplicit == nil || *value.InitiatorImplicit != "fixture-original" {
		t.Fatal("builder borrowed the input text")
	}
	if _, err := resource.NewLocalization(resource.LocalizationInput{}); err == nil {
		t.Fatal("empty mandatory language accepted")
	}
}

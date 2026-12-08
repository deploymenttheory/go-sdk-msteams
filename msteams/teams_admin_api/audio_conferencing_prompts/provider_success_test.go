package audioconferencingprompts_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/audio_conferencing_prompts"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	"github.com/go-resty/resty/v2"
)

const getCommand = "Get-CsTeamsAudioConferencingCustomPromptsConfiguration"

// The fixture is an actual Core getter projection authored locally by the pinned
// probe. It is not a captured successful tenant response or uploaded asset.
func assertAuthoredPrompts(t *testing.T, v *resource.Configuration, raw []byte) {
	t.Helper()
	if v == nil || v.Identity == nil || *v.Identity != "Global" || len(v.Prompts) != 1 || len(v.Packages) != 1 || !bytes.Equal(v.RawJSON, bytes.TrimSpace(raw)) {
		t.Fatal("typed configuration or owned raw projection lost")
	}
	p, q := v.Prompts[0], v.Packages[0]
	if p == nil || p.Identity != nil || p.ID == nil || *p.ID != "00000000-0000-0000-0000-000000000001" || p.Name == nil || *p.Name != "example" || p.AudioPrompt != nil || p.TextPrompt == nil || *p.TextPrompt != "authored text" || p.Type == nil || *p.Type != "FutureType" || p.Locale == nil || *p.Locale != "xx-future" {
		t.Fatal("prompt getter projection lost")
	}
	if q == nil || q.Identity != nil || q.ID == nil || *q.ID != "00000000-0000-0000-0000-000000000002" || q.Name == nil || *q.Name != "example package" || q.DefaultLocale == nil || *q.DefaultLocale != "xx-future" {
		t.Fatal("package getter projection lost")
	}
	for _, refs := range [][]*string{q.InboundStartRecordingPrompt, q.InboundEndRecordingPrompt, q.OutboundStartRecordingPrompt, q.OutboundEndRecordingPrompt, q.MeetingStartRecordingPrompt, q.MeetingEndRecordingPrompt} {
		if !reflect.DeepEqual(refs, []*string{new("00000000-0000-0000-0000-000000000001"), nil}) {
			t.Fatal("nullable package references lost")
		}
	}
}

func TestUnitPromptsAuthoredTypedReadListAndFilters(t *testing.T) {
	t.Parallel()
	raw := readResponseFixture(t, "primary_authored_get.json")
	for _, op := range []string{"read", "list", "Glo?al", " "} {
		path, body := collection, "["+string(raw)+"]"
		if op == "read" {
			path, body = item, string(raw)
		}
		run(t, testutil.Case{Name: map[string]string{"read": "read", "list": "list", "Glo?al": "wildcard-filter", " ": "whitespace-filter"}[op], Steps: []testutil.Exchange{wire("GET", path, getCommand, nil, 200, body)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			s := sdk.TeamsAdminAPI.AudioConferencingCustomPrompts
			if op == "read" {
				v, r, e := s.GetById(ctx, "Global")
				if e == nil {
					assertAuthoredPrompts(t, v, raw)
				}
				return testutil.Observation{Response: r, Err: e}
			}
			var values []*resource.Configuration
			var r *resty.Response
			var e error
			if op == "list" {
				values, r, e = s.List(ctx)
			} else {
				values, r, e = s.ListFiltered(ctx, op)
			}
			if e == nil {
				if op == " " {
					if len(values) != 0 {
						t.Fatal("whitespace became unfiltered")
					}
				} else {
					if len(values) != 1 {
						t.Fatal("typed list count changed")
					}
					assertAuthoredPrompts(t, values[0], raw)
				}
			}
			return testutil.Observation{Response: r, Err: e}
		}})
	}
}

func TestUnitPromptsPatchTypedAndMalformedAcceptedReplies(t *testing.T) {
	t.Parallel()
	raw := readResponseFixture(t, "primary_authored_get.json")
	for _, malformed := range []bool{false, true} {
		body := string(raw)
		if malformed {
			body = `{"Prompts":[{"Id":"invalid-guid"}]}`
		}
		run(t, testutil.Case{Name: "authored-accepted-patch", Steps: []testutil.Exchange{wire("PATCH", item, setCommand, json.RawMessage(`{"Identity":"Global","Prompts":[]}`), 200, body)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
			v, r, e := sdk.TeamsAdminAPI.AudioConferencingCustomPrompts.UpdateById(ctx, "Global", resource.UpdateRequest{Settings: resource.Settings{Prompts: policy.Set[[]*resource.Prompt](nil)}})
			if r == nil || r.StatusCode() != 200 || string(r.Body()) != body {
				t.Fatal("accepted PATCH lost raw receipt")
			}
			if malformed {
				if !errors.Is(e, client.ErrDecode) || v != nil {
					t.Fatal("malformed accepted PATCH lost decode error or invented value")
				}
				return testutil.Observation{Response: r}
			}
			if e == nil {
				assertAuthoredPrompts(t, v, raw)
			}
			return testutil.Observation{Response: r, Err: e}
		}})
	}
}

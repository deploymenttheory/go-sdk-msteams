package teamscustombannertext_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_custom_banner_text"
)

// Primary-authored Core Banner model and selector grammar, not a tenant capture.
// Current public New examples also bind nonempty Text/Description; pinned 8.1.0
// metadata/setter rules remain authoritative over the drifting help signature.
// Text is this resource's string, not recording-message localization data.
const authoredBannerIdentity = "Global/" + relative
const authoredBanner = `{"Identity":"` + authoredBannerIdentity + `","Id":"` + relative + `","Text":"fixture text","Description":null,"Future":false}`

func verifyAuthoredBanner(t *testing.T, value *resource.Banner) {
	t.Helper()
	if value == nil || value.Identity == nil || *value.Identity != authoredBannerIdentity || value.ID == nil || *value.ID != relative || value.Text == nil || *value.Text != "fixture text" || value.Description != nil || string(value.RawFields["Description"]) != "null" || string(value.RawFields["Future"]) != "false" {
		t.Fatal("banner lost typed identity/text, nullable description or raw extension")
	}
}

func TestUnitBannerAuthoredSelectorResponses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, operation, selector, method, command, path string
		body                                             json.RawMessage
		status                                           int
	}{
		{"get-identity", "get", "identity", "GET", "Get-CsTeamsCustomBannerText", item, nil, 200},
		{"create-identity", "create", "identity", "POST", newCommand, collection, json.RawMessage(`{"Identity":"` + authoredBannerIdentity + `","Id":"` + relative + `","Text":"fixture text","Description":"fixture description"}`), 201},
		{"patch-identity", "patch", "identity", "PATCH", setCommand, item, json.RawMessage(`{"Identity":"` + authoredBannerIdentity + `","Text":"","Description":null}`), 204},
		{"remove-identity", "remove", "identity", "DELETE", deleteCommand, item, json.RawMessage(`{"Identity":"` + authoredBannerIdentity + `"}`), 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := ""

			want := testutil.Expected{Body: []byte{}}
			if tc.operation == "get" || tc.operation == "create" {
				reply = authoredBanner
				want = testutil.Expected{JSON: json.RawMessage(reply), Body: []byte(reply)}
			}
			run(t, testutil.Case{Name: "typed-" + tc.name, Steps: []testutil.Exchange{wire(tc.method, tc.path, tc.command, tc.body, tc.status, reply)}, Want: want, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				s := sdk.TeamsAdminAPI.TeamsCustomBannerTexts
				var value *resource.Banner
				var observed testutil.Observation
				switch tc.operation {
				case "get":
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.GetById(ctx, "Global/"+relative)
					} else {
						value, observed.Response, observed.Err = s.GetById(ctx, authoredBannerIdentity)
					}
				case "create":
					input := resource.CreateRequest{Text: "fixture text", Description: policy.Set("fixture description")}
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.Create(ctx, "Global/"+relative, input)
					} else {
						value, observed.Response, observed.Err = s.Create(ctx, authoredBannerIdentity, input)
					}
				case "patch":
					input := resource.UpdateRequest{Settings: resource.Settings{Text: policy.Set(""), Description: policy.Null[string]()}}
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.UpdateById(ctx, "Global/"+relative, input)
					} else {
						value, observed.Response, observed.Err = s.UpdateById(ctx, authoredBannerIdentity, input)
					}
				default:
					if tc.selector == "id" {
						value, observed.Response, observed.Err = s.DeleteById(ctx, "Global/"+relative, policy.Controls{})
					} else {
						value, observed.Response, observed.Err = s.DeleteById(ctx, authoredBannerIdentity, policy.Controls{})
					}
				}
				if observed.Err == nil {
					if tc.operation == "get" || tc.operation == "create" {
						verifyAuthoredBanner(t, value)
					} else if value != nil {
						t.Fatal("empty banner receipt fabricated a policy or readback")
					}
				}
				observed.Value = value
				return observed
			}})
		})
	}
}

func TestUnitBannerAuthoredNonemptyFilterPreservesTypedItem(t *testing.T) {
	t.Parallel()
	other := strings.ReplaceAll(authoredBanner, relative, "01234567-89ab-cdef-0123-456789abcdee")
	reply := "[" + other + "," + authoredBanner + "]"
	want := "[" + authoredBanner + "]"
	run(t, testutil.Case{Name: "nonempty-banner-filter", Steps: []testutil.Exchange{wire("GET", collection, "Get-CsTeamsCustomBannerText", nil, 200, reply)}, Want: testutil.Expected{JSON: json.RawMessage(want), Body: []byte(reply)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		values, response, err := sdk.TeamsAdminAPI.TeamsCustomBannerTexts.ListFiltered(ctx, "*"+relative)
		if err == nil {
			if len(values) != 1 {
				t.Fatal("nonempty banner filter selected the wrong resource")
			}
			verifyAuthoredBanner(t, values[0])
		}
		return testutil.Observation{Value: values, Response: response, Err: err}
	}})
}

func TestUnitBannerAuthoredMalformed200RetainsResponse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, reply string }{
		{"invalid-id", `{"Id":"not-a-guid"}`},
		{"null-text", `{"Text":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run(t, testutil.Case{Name: tc.name, Steps: []testutil.Exchange{wire("GET", item, "Get-CsTeamsCustomBannerText", nil, 200, tc.reply)}, Want: testutil.Expected{Body: []byte(tc.reply), Error: client.ErrDecode}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				value, response, err := sdk.TeamsAdminAPI.TeamsCustomBannerTexts.GetById(ctx, "Global/"+relative)
				if value != nil {
					t.Fatal("malformed banner reply exposed a fabricated result")
				}
				return testutil.Observation{Response: response, Err: err}
			}})
		})
	}
}

func TestUnitBannerAuthoredUpdateAndExplicitReadback(t *testing.T) {
	t.Parallel()
	const updated = `{"Identity":"` + authoredBannerIdentity + `","Id":"` + relative + `","Text":"updated text","Description":null,"Future":false}`
	steps := []testutil.Exchange{
		wire("PATCH", item, setCommand, json.RawMessage(`{"Identity":"`+authoredBannerIdentity+`","Text":"updated text","Description":null}`), 204, ""),
		wire("GET", item, "Get-CsTeamsCustomBannerText", nil, 200, updated),
	}
	// Authored write and explicit read responses verify the direct request sequence;
	// these replies do not establish actual server persistence or bot display.
	run(t, testutil.Case{Name: "banner-update", Steps: steps, Want: testutil.Expected{JSON: json.RawMessage(updated), Body: []byte(updated)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		s := sdk.TeamsAdminAPI.TeamsCustomBannerTexts
		result, response, err := s.UpdateById(ctx, authoredBannerIdentity, resource.UpdateRequest{Settings: resource.Settings{Text: policy.Set("updated text"), Description: policy.Null[string]()}})
		if err != nil || response == nil || response.StatusCode() != 204 || result != nil {
			t.Fatal("direct banner update returned an unexpected resource")
		}
		value, response, err := s.GetById(ctx, "Global/"+relative)
		if err == nil && (value == nil || value.ID == nil || *value.ID != relative || value.Text == nil || *value.Text != "updated text" || value.Description != nil || string(value.RawFields["Description"]) != "null") {
			t.Fatal("authored banner readback lost identity, updated text or explicit null")
		}
		return testutil.Observation{Value: value, Response: response, Err: err}
	}})
}

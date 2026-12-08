package teamscustombannertext_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_custom_banner_text"
)

func TestUnitBannerTypedProviderAndSelectors(t *testing.T) {
	t.Parallel()

	for _, f := range requestInputs(t) {
		if f.Name == "create-default-id" {
			continue
		}
		for _, mode := range []auth.Mode{auth.Application, auth.Delegated} {
			x := f.Observed.Request

			command := x.CmdletName
			if x.Method == "" {
				command = setCommand
				if f.Operation == "create" {
					command = newCommand
				}
			}
			c := testutil.Case{Name: f.Name + "-" + string(mode), Mode: mode}
			if x.Method != "" {
				var body json.RawMessage
				if x.Body != "" {
					body = json.RawMessage(x.Body)
					// Retain captured setting bytes; the native SDK uses one full identity selector.
					var fields map[string]json.RawMessage
					if err := json.Unmarshal(body, &fields); err != nil {
						t.Fatal(err)
					}
					identity := f.Identity
					if f.Selector == "relative" {
						identity = "Global/" + f.ID
					}
					fields["Identity"], _ = json.Marshal(identity)
					delete(fields, "Id")
					if f.Operation == "create" {
						fields["Id"], _ = json.Marshal(strings.Split(identity, "/")[1])
					}
					body, _ = json.Marshal(fields)

				}
				c.Steps = []testutil.Exchange{wire(x.Method, strings.TrimPrefix(x.Url, origin), command, body, f.Status, f.Response)}
			}
			if len(c.Steps) == 0 {
				c.Want.Error = resource.ErrInput
			} else {
				// These retained vectors prove rejected request bytes, not decoding.
				if f.Status != 400 || f.Response != "" {
					t.Fatal("rejected-wire vector unexpectedly contains a response contract")
				}
				c.Want = testutil.Expected{APIError: &client.APIError{Backend: client.TeamsAdmin, StatusCode: 400}}
			}
			c.Invoke = func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				s := sdk.TeamsAdminAPI.TeamsCustomBannerTexts
				controls := policy.Controls{}
				if f.ForceMode >= 0 {
					controls.Force = new(f.ForceMode == 1)
				}
				var settings resource.Settings
				if json.Unmarshal([]byte(f.Input), &settings) != nil {
					return testutil.Observation{Err: resource.ErrInput}
				}
				switch f.Operation {
				case "read":
					if f.Selector == "relative" {
						v, r, e := s.GetById(ctx, "Global/"+f.ID)
						return testutil.Observation{Value: v, Response: r, Err: e}
					}
					v, r, e := s.GetById(ctx, f.Identity)
					return testutil.Observation{Value: v, Response: r, Err: e}
				case "list":
					v, r, e := s.List(ctx)
					return testutil.Observation{Value: v, Response: r, Err: e}
				case "create":
					text, _ := settings.Text.Value()
					input := resource.CreateRequest{Text: text, Description: settings.Description, Controls: controls}
					if f.Selector == "relative" {
						v, r, e := s.Create(ctx, "Global/"+f.ID, input)
						return testutil.Observation{Value: v, Response: r, Err: e}
					}
					v, r, e := s.Create(ctx, f.Identity, input)
					return testutil.Observation{Value: v, Response: r, Err: e}
				case "patch":
					input := resource.UpdateRequest{Settings: settings, Controls: controls}
					if f.Selector == "relative" {
						v, r, e := s.UpdateById(ctx, "Global/"+f.ID, input)
						return testutil.Observation{Value: v, Response: r, Err: e}
					}
					v, r, e := s.UpdateById(ctx, f.Identity, input)
					return testutil.Observation{Value: v, Response: r, Err: e}
				case "delete":
					if f.Selector == "relative" {
						v, r, e := s.DeleteById(ctx, "Global/"+f.ID, controls)
						return testutil.Observation{Value: v, Response: r, Err: e}
					}
					v, r, e := s.DeleteById(ctx, f.Identity, controls)
					return testutil.Observation{Value: v, Response: r, Err: e}
				}
				return testutil.Observation{Err: resource.ErrInput}
			}
			run(t, c)
		}
	}
}
func TestUnitBannerFiltersUseRealResponses(t *testing.T) {
	t.Parallel()
	raw := readResponseFixture(t, "list.json")
	var rows []json.RawMessage
	if json.Unmarshal(raw, &rows) != nil {
		t.Fatal("invalid real list fixture")
	}
	identities := func(row json.RawMessage) string {
		var value struct {
			Identity string `json:"Identity"`
		}
		if json.Unmarshal(row, &value) != nil {
			t.Fatal("invalid real list identity")
		}
		return value.Identity
	}
	slices.SortStableFunc(rows, func(a, b json.RawMessage) int {
		left, right := strings.EqualFold(identities(a), "Global"), strings.EqualFold(identities(b), "Global")
		if left == right {
			return 0
		}
		if left {
			return -1
		}
		return 1
	})
	cases := []struct {
		Name, Pattern, OnlyID string
		Empty                 bool
	}{
		{Name: "list"}, {Name: "all", Pattern: "*"}, {Name: "global", Pattern: "Global", OnlyID: "Global"},
		{Name: "missing", Pattern: "__sdk_missing_fixture__", Empty: true},
		{Name: "whitespace", Pattern: " ", Empty: true},
	}
	for _, row := range rows {
		id := identities(row)
		if strings.HasPrefix(id, "Tag:") && !strings.ContainsAny(id, "*?[]`") {
			cases = append(cases, struct {
				Name, Pattern, OnlyID string
				Empty                 bool
			}{Name: "tag-prefix", Pattern: strings.TrimPrefix(id, "Tag:"), OnlyID: id})
			break
		}
	}
	for _, tc := range cases {
		want := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			if !tc.Empty && (tc.OnlyID == "" || strings.EqualFold(identities(row), tc.OnlyID)) {
				want = append(want, row)
			}
		}
		expected, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		result, err := testutil.Run(t.Context(), testutil.Case{
			Name:  "real-filter-" + tc.Name,
			Steps: responseFixtureSteps(t, "/Skype.Policy/configurations/CustomBannerText", 200, raw), Want: testutil.Expected{Status: 200, JSON: expected, Body: raw},
			Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				service := sdk.TeamsAdminAPI.TeamsCustomBannerTexts
				if tc.Pattern == "" {
					value, response, err := service.List(ctx)
					return testutil.Observation{Value: value, Response: response, Err: err}
				}
				value, response, err := service.ListFiltered(ctx, tc.Pattern)
				return testutil.Observation{Value: value, Response: response, Err: err}
			},
		})
		if err != nil || !result.Passed() {
			t.Fatalf("real filtering response differs: %v %+v", err, result.Differences())
		}
	}

}

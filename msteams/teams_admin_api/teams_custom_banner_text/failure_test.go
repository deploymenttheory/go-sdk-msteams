package teamscustombannertext_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	resource "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_custom_banner_text"
)

func TestUnitBannerMutationsNeverReplayInEitherSelector(t *testing.T) {
	t.Parallel()

	for _, byID := range []bool{false} {
		for _, op := range []string{"create", "patch", "delete"} {
			for _, status := range []int{400, 401, 403, 429, 503} {
				method, command, path, set, body := "POST", newCommand, collection, "Identity", `{"Identity":"Global/`+relative+`","Id":"`+relative+`","Text":"fixture"}`
				if byID {
					set = "ParentAndRelativeKey"
					body = `{"Identity":"Global/` + relative + `","Id":null,"Text":"fixture"}`
				}
				if op == "patch" {
					method, command, path = "PATCH", setCommand, item
					body = `{"Identity":"Global/` + relative + `","Description":null}`
					if byID {
						body = `{"Id":null,"Description":null}`
					}
				}
				if op == "delete" {
					method, command, path = "DELETE", deleteCommand, item
					body = `{"Identity":"Global/` + relative + `"}`
					if byID {
						body = `{"Id":"` + relative + `"}`
					}
				}
				run(t, testutil.Case{Name: fmt.Sprintf("%s-%s-%d", strings.ToLower(set), op, status), Steps: []testutil.Exchange{wire(method, path, command, json.RawMessage(body), status, `{"Message":"fixture-private"}`)}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
					s := sdk.TeamsAdminAPI.TeamsCustomBannerTexts
					var o testutil.Observation
					switch op {
					case "create":
						input := resource.CreateRequest{Text: "fixture"}
						if byID {
							_, r, e := s.Create(ctx, "Global/"+relative, input)
							o = testutil.Observation{Response: r, Err: e}
						} else {
							_, r, e := s.Create(ctx, "Global/"+relative, input)
							o = testutil.Observation{Response: r, Err: e}
						}
					case "patch":
						input := resource.UpdateRequest{Settings: resource.Settings{Description: policy.Null[string]()}}
						if byID {
							_, r, e := s.UpdateById(ctx, "Global/"+relative, input)
							o = testutil.Observation{Response: r, Err: e}
						} else {
							_, r, e := s.UpdateById(ctx, "Global/"+relative, input)
							o = testutil.Observation{Response: r, Err: e}
						}
					case "delete":
						if byID {
							_, r, e := s.DeleteById(ctx, "Global/"+relative, policy.Controls{})
							o = testutil.Observation{Response: r, Err: e}
						} else {
							_, r, e := s.DeleteById(ctx, "Global/"+relative, policy.Controls{})
							o = testutil.Observation{Response: r, Err: e}
						}
					}
					var api *client.APIError
					if !errors.As(o.Err, &api) || api.StatusCode != status || strings.Contains(fmt.Sprint(o.Err), "fixture-private") {
						return testutil.Observation{Err: errors.New("mutation status/redaction changed")}
					}
					o.Err = nil
					return o
				}})
			}
		}
	}
}
func TestUnitBannerLocalInputContextAndBackendGuards(t *testing.T) {
	t.Parallel()
	run(t, testutil.Case{Name: "local-input-context-backend", Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		s := sdk.TeamsAdminAPI.TeamsCustomBannerTexts
		for _, id := range []string{"", " ", ".", "..", "bad\\id", "bad\nidentity"} {
			if _, _, e := s.GetById(ctx, id); !errors.Is(e, resource.ErrInput) {
				return testutil.Observation{Err: errors.New("invalid identity accepted")}
			}
		}
		if _, _, e := s.ListFiltered(ctx, ""); !errors.Is(e, resource.ErrInput) {
			return testutil.Observation{Err: errors.New("empty Filter accepted")}
		}
		if _, _, e := s.Create(ctx, "Global/00000000-0000-4000-8000-000000000031", resource.CreateRequest{}); !errors.Is(e, resource.ErrInput) {
			return testutil.Observation{Err: errors.New("mandatory New text missing")}
		}
		settings := resource.Settings{Text: policy.Null[string]()}
		if _, _, e := s.UpdateById(ctx, "Global/"+relative, resource.UpdateRequest{Settings: settings}); !errors.Is(e, resource.ErrInput) {
			return testutil.Observation{Err: errors.New("null Text performed a read")}
		}
		if _, _, e := s.UpdateById(ctx, "Global/"+relative, resource.UpdateRequest{}); !errors.Is(e, resource.ErrInput) {
			return testutil.Observation{Err: errors.New("empty Set performed a read")}
		}
		graph, e := client.NewScope(client.Graph, sdk.TeamsAdminAPI.Scope().Session())
		if e != nil {
			return testutil.Observation{Err: e}
		}
		if _, _, e := resource.NewService(graph).List(ctx); !errors.Is(e, client.ErrDestination) {
			return testutil.Observation{Err: errors.New("wrong backend accepted")}
		}
		for _, missing := range []*resource.Service{nil, {}, resource.NewService(nil)} {
			if _, _, e := missing.List(ctx); !errors.Is(e, client.ErrClosed) {
				return testutil.Observation{Err: errors.New("missing service accepted")}
			}
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if _, _, e := s.Create(canceled, "Global/00000000-0000-4000-8000-000000000031", resource.CreateRequest{Text: "fixture"}); !errors.Is(e, context.Canceled) {
			return testutil.Observation{Err: errors.New("canceled create acquired credentials")}
		}
		return testutil.Observation{}
	}})
}

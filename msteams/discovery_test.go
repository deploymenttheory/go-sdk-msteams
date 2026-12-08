package msteams_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/go-resty/resty/v2"
)

type discoveryTransport func(*http.Request) (*http.Response, error)

func (f discoveryTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUnitServicesShareDiscoveryWithinOneClientOnly(t *testing.T) {
	t.Parallel()
	discoveries := map[string]int{}
	requests := 0
	transport := discoveryTransport(func(request *http.Request) (*http.Response, error) {
		requests++
		identity := strings.TrimPrefix(request.Header.Get("Authorization"), "Bearer ")
		body := `{}`
		switch request.URL.Path {
		case "/Teams.Tenant/serviceDiscovery":
			discoveries[identity]++
			body = fmt.Sprintf(`{"Endpoints":{"AdminServiceEndpoint":"%s.example.invalid"}}`, identity)
		case "/Skype.Policy/configurations/TeamsMessagingPolicy/configuration/Global":
			if request.Header.Get("X-MS-Target-Uri") != "" {
				t.Error("compiled read unexpectedly used discovery")
			}
			body = `{"Identity":"Global"}`
		default:
			if request.Method != http.MethodPatch || !strings.HasPrefix(request.URL.Path, "/Skype.Policy/users/fixture/policies/") {
				t.Errorf("unexpected operation: %s %s", request.Method, request.URL.Path)
			}
			if request.Header.Get("X-MS-Target-Uri") != "https://"+identity+".example.invalid/" {
				t.Error("discovery crossed client identity or was not reused")
			}
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
	})
	for _, identity := range []string{"first", "second"} {
		before := requests
		c, err := msteams.NewClient(&auth.Config{Method: auth.SuppliedTokens, TenantID: identity, IdentityID: identity, TokenMode: auth.Application, AccessTokens: map[string]auth.Token{auth.TeamsAdminAudience: {AccessToken: identity, ExpiresAt: time.Now().Add(time.Hour)}}}, msteams.WithHTTPClient(&http.Client{Transport: transport}))
		if err != nil {
			t.Fatal(err)
		}
		closeClient(t, c)
		if requests != before {
			t.Fatal("construction performed discovery")
		}
		if _, _, err := c.TeamsAdminAPI.TeamsMessagingPolicies.GetById(t.Context(), "Global"); err != nil {
			t.Fatal(err)
		}
		if discoveries[identity] != 0 {
			t.Fatal("compiled resource read performed discovery")
		}
		for _, assign := range []func(context.Context, string, string) (*resty.Response, error){
			c.TeamsAdminAPI.TeamsMessagingPolicies.AssignToUser,
			c.TeamsAdminAPI.TeamsMeetingPolicies.AssignToUser,
			c.TeamsAdminAPI.TeamsCallHoldPolicies.AssignToUser,
			c.TeamsAdminAPI.TeamsChannelsPolicies.AssignToUser,
			c.TeamsAdminAPI.TeamsFeedbackPolicies.AssignToUser,
			c.TeamsAdminAPI.TeamsVoiceApplicationsPolicies.AssignToUser,
			c.TeamsAdminAPI.TeamsUpdateManagementPolicies.AssignToUser,
			c.TeamsAdminAPI.TeamsCallParkPolicies.AssignToUser,
		} {
			if _, err := assign(t.Context(), "fixture", "policy"); err != nil {
				t.Fatal(err)
			}
		}
		if discoveries[identity] != 1 {
			t.Fatalf("expected one discovery for %s, got %d", identity, discoveries[identity])
		}
	}
}

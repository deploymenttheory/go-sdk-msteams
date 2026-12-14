package teamscallparkpolicyacc

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	callPark "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_call_park_policy"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

// TestAccCallParkPolicyCRUD manages one uniquely named unassigned policy.
// It never changes Global or grants a policy to a tenant, user or group.
func TestAccCallParkPolicyCRUD(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid lab configuration")
	}
	if err := cfg.Require(lab.Mutation); errors.Is(err, lab.ErrDisabled) {
		t.Skip("call park CRUD requires explicit mutation opt-in and recovery directory")
	} else if err != nil {
		t.Fatal("invalid mutation enablement")
	}
	oracle := labkit.OracleEnabled(t)
	sdk, binding, _ := labkit.SDKClient(t)
	service := sdk.TeamsAdminAPI.TeamsCallParkPolicies
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private call park recovery journal unavailable")
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(ctx, map[string]lab.Handler{"call-park-policy": callParkPolicyCleanup{service}}); err != nil {
			t.Error("call park policy cleanup unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("call park recovery journal close failed")
		}
	})
	name, err := journal.FixtureName("call-park-policy")
	if err != nil {
		t.Fatal(err)
	}
	entry, err := journal.PlanCreate("call-park-policy", name)
	if err != nil {
		t.Fatal("call park create intent not journaled")
	}
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	replacements := map[string]string{name: "fixture-policy"}
	initial := "SDK lab non-default initial description"
	created, response, err := service.Create(ctx, callPark.CreateRequest{Identity: name, Settings: callPark.Settings{Description: new(initial), AllowCallPark: new(true), ParkTimeoutSeconds: new(int64(180))}})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("call park policy create failed; recovery journal retained")
	}
	if response == nil || response.StatusCode() != http.StatusCreated || created == nil ||
		!labkit.SamePolicyName(created.Identity, name) || created.Description == nil || *created.Description != initial {
		t.Fatal("create did not return the saved policy with its POST response")
	}
	labkit.WriteResponseFixture(t, "teams_call_park_policy", "create", response, replacements)
	var value *callPark.Policy
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		read, response, err := service.GetById(ctx, name)
		if labkit.IsHTTP(err, 404) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		matched := read != nil && read.Identity != "" && labkit.SamePolicyName(read.Identity, name) && read.Description != nil && *read.Description == initial && read.AllowCallPark != nil && *read.AllowCallPark && read.ParkTimeoutSeconds != nil && *read.ParkTimeoutSeconds == 180
		if matched {
			value = read
			labkit.WriteResponseFixture(t, "teams_call_park_policy", "create_readback", response, replacements)
		}
		return matched, nil
	}); err != nil {
		t.Fatal("call park non-default create read-back did not converge")
	}
	identity := value.Identity
	if err := journal.Applied(entry, identity); err != nil {
		t.Fatal("call park creation receipt not journaled")
	}
	compare := func(value *callPark.Policy) {
		if !oracle {
			return
		}
		tenant, _, ok := strings.Cut(binding, "|")
		if !ok {
			t.Fatal("call park tenant binding unavailable")
		}
		actual := callParkPolicyOracleForIdentity(t, ctx, tenant, identity)
		if !matchesCallParkGetterProjection(value, actual.Settings) {
			t.Fatal("SDK and PowerShell call park policy projections differ")
		}
		t.Log("PowerShell 8.1.0 / Go policy read parity: passed")
	}
	t.Log("policy create/read-back: passed")
	compare(value)
	updated := "SDK lab non-default updated description"
	response, err = service.UpdateById(ctx, identity, callPark.UpdateRequest{Description: new(updated)})
	if err != nil {
		labkit.LogAccessResponse(t, response, err)
		t.Fatal("call park sparse update failed")
	}
	labkit.WriteResponseFixture(t, "teams_call_park_policy", "update", response, replacements)
	if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		read, response, err := service.GetById(ctx, identity)
		if err != nil {
			return false, err
		}
		matched := read != nil && read.Description != nil && *read.Description == updated && read.AllowCallPark != nil && *read.AllowCallPark && read.ParkTimeoutSeconds != nil && *read.ParkTimeoutSeconds == 180
		if matched {
			value = read
			labkit.WriteResponseFixture(t, "teams_call_park_policy", "update_readback", response, replacements)
		}
		return matched, nil
	}); err != nil {
		t.Fatal("call park update or omitted-field preservation did not converge")
	}
	t.Log("policy update/read-back and omission: passed")
	compare(value)
	values, listResponse, err := service.List(ctx)
	if err != nil {
		t.Fatal("call park policy list failed")
	}
	count := 0
	for _, item := range values {
		if item.Identity != "" && labkit.SamePolicyName(item.Identity, name) {
			count++
		}
	}
	if count != 1 {
		t.Fatal("owned call park policy missing or ambiguous in list")
	}
	labkit.WriteResponseFixture(t, "teams_call_park_policy", "owned_list", listResponse, replacements)
	t.Log("policy list: passed")
	if deletedResponse, err := service.DeleteById(ctx, identity); err != nil {
		labkit.LogAccessResponse(t, deletedResponse, err)
		t.Fatal("owned policy delete failed")
	} else {
		labkit.WriteResponseFixture(t, "teams_call_park_policy", "delete", deletedResponse, map[string]string{name: "fixture-policy"})
	}
	if err := (callParkPolicyCleanup{service}).Delete(ctx, lab.Entry{Fixture: name, ResourceID: identity}); err != nil {
		t.Fatal("call park deletion and independent absence were not verified")
	}
	_, response, err = service.GetById(ctx, identity)
	if !labkit.IsHTTP(err, 404) {
		t.Fatal("call park deleted policy did not return typed404")
	}
	labkit.WriteResponseFixture(t, "teams_call_park_policy", "get_deleted", response, replacements)
	t.Log("policy delete/absence: passed")
	t.Log("call park policy create/read/update/list/delete and omitted-field preservation verified")
}

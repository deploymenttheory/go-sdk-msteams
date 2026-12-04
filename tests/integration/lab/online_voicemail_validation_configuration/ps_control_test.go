package onlinevoicemailvalidationconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func logPSVoicemailControl(t *testing.T, action string, result psVoicemailResult) {
	t.Helper()
	if result.Stage == "" {
		result.Stage = "unknown"
		result.Category = "other"
	}
	// The pair belongs exclusively to the private pipe and encrypted journal.
	public := struct {
		Action             string `json:"action"`
		Success            bool   `json:"success"`
		Stage              string `json:"stage"`
		Status             int    `json:"status"`
		Category           string `json:"category"`
		PolicyRPCode       int    `json:"policy_rp_code"`
		AADSTSCode         int    `json:"aadsts_code"`
		IDXCode            int    `json:"idx_code"`
		SDKUpdateQualified bool   `json:"sdk_update_qualified"`
	}{Action: action, Success: result.Success, Stage: result.Stage, Status: result.Status, Category: result.Category, PolicyRPCode: result.PolicyRPCode, AADSTSCode: result.AADSTSCode, IDXCode: result.IDXCode}
	if raw, err := json.Marshal(public); err == nil {
		t.Logf("[DEBUG-voicemail185-ps-control] %s", raw)
	}
}

func TestAccVoicemailValidationPowerShellSetControl(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid PowerShell control configuration")
	}
	if err := cfg.Require(lab.Consequential); errors.Is(err, lab.ErrDisabled) {
		t.Skip("PowerShell control requires exact consequential opt-in")
	} else if err != nil {
		t.Fatal("invalid PowerShell control enablement")
	}
	if os.Getenv("MSTEAMS_LAB_AUTH_METHOD") != "certificate" || os.Getenv("GITHUB_JOB") != "voicemail-certificate-write" || os.Getenv("MSTEAMS_LAB_PS_VOICEMAIL_CONTROL") != "1" || os.Getenv("GITHUB_EVENT_NAME") != "workflow_dispatch" {
		t.Fatal("PowerShell control requires its exact certificate job and singleton manual selector")
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("PowerShell control requires pinned independent reads")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	handler := psVoicemailHandler(sdk)
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	original, err := handler.read(ctx)
	if err != nil {
		t.Fatal("complete original voicemail projection unavailable; control refused")
	}
	compare := func(want psVoicemailPair) {
		native, err := handler.read(ctx)
		if err != nil || !native.same(want) {
			t.Fatal("PowerShell control independent SDK read differs")
		}
		result, err := handler.run(ctx, psVoicemailRequest{Action: "read", Tenant: handler.tenant, App: handler.app, Identity: "Global"})
		logPSVoicemailControl(t, "read", result)
		if err != nil || result.Pair == nil || !result.Pair.same(want) {
			t.Fatal("PowerShell control complete pinned read differs")
		}
		t.Log("PowerShell control / SDK read comparison: passed")
	}
	compare(original)
	if original.nullURI() {
		logPSVoicemailControl(t, "preflight", psVoicemailResult{Stage: "precondition", Category: "unsupported-null-binding"})
		t.Fatal("PowerShell null URI binding cannot preserve the original; no Set invoked")
	}
	want := !*original.Enabled
	snapshot := psVoicemailSnapshot{Version: 1, Tenant: handler.tenant, App: handler.app, Identity: "Global", Original: original, Expected: psVoicemailPair{Enabled: &want, URI: append(json.RawMessage(nil), original.URI...)}}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal("PowerShell control snapshot unavailable")
	}
	defer clear(raw)
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private PowerShell control journal unavailable")
	}
	handlers := map[string]lab.Handler{psVoicemailKind: handler}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer cancel()
		if _, err := journal.Recover(cleanup, handlers); err != nil {
			t.Error("PowerShell control recovery unresolved; private journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("PowerShell control journal close failed")
		}
	})
	entry, err := journal.PlanRestore(psVoicemailKind, "Global", raw)
	if err != nil {
		t.Fatal("complete PowerShell restoration intent not persisted")
	}
	request := psVoicemailRequest{Action: "noop", Tenant: handler.tenant, App: handler.app, Identity: "Global", Snapshot: &snapshot}
	result, err := handler.run(ctx, request)
	logPSVoicemailControl(t, "noop", result)
	if err != nil || result.Pair == nil || !result.Pair.same(original) {
		t.Fatal("PowerShell original-pair no-op failed; Boolean toggle refused")
	}
	compare(original)
	t.Log("PowerShell voicemail original-pair no-op/read-back: passed")
	request.Action = "toggle"
	result, err = handler.run(ctx, request)
	logPSVoicemailControl(t, "toggle", result)
	if err != nil || result.Pair == nil || !result.Pair.same(snapshot.Expected) {
		t.Fatal("PowerShell control Boolean update failed; recovery intent retained")
	}
	if err := journal.Applied(entry, "Global"); err != nil {
		t.Fatal("PowerShell control receipt not journaled")
	}
	compare(snapshot.Expected)
	t.Log("PowerShell voicemail Boolean update/read-back: passed")
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("PowerShell control original pair restoration failed")
	}
	compare(original)
	t.Log("PowerShell voicemail original-pair restoration/read-back: passed")
}

package onlinevoicemailvalidationconfigurationacc

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

func psControlSnapshot(t *testing.T, uri string) psVoicemailSnapshot {
	t.Helper()
	enabled, want := true, false
	return psVoicemailSnapshot{Version: 1, Tenant: "00000000-0000-4000-8000-000000000001", App: "00000000-0000-4000-8000-000000000002", Identity: "Global", Original: psVoicemailPair{Enabled: &enabled, URI: json.RawMessage(uri)}, Expected: psVoicemailPair{Enabled: &want, URI: json.RawMessage(uri)}}
}

func TestUnitPowerShellVoicemailRecoveryReopensAndSurvivesLostReceipts(t *testing.T) {
	for _, uri := range []string{`"HTTPS://example.invalid/KeepCase?x=1"`} {
		t.Run(uri, func(t *testing.T) {
			snapshot := psControlSnapshot(t, uri)
			raw, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(t.TempDir(), "journals")
			binding := snapshot.Tenant + "|commercial|" + snapshot.App
			journal, err := lab.NewJournal(root, binding)
			if err != nil {
				t.Fatal(err)
			}
			_, err = journal.PlanRestore(psVoicemailKind, "Global", raw)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, journal.FileName())
			if err := journal.Close(); err != nil {
				t.Fatal(err)
			}
			// The forward PS write committed but its response/Applied receipt was lost.
			state := snapshot.Expected
			calls := 0
			loseRestoreReceipt := true
			handler := psVoicemailCleanup{tenant: snapshot.Tenant, app: snapshot.App, read: func(ctx context.Context) (psVoicemailPair, error) {
				if err := ctx.Err(); err != nil {
					return psVoicemailPair{}, err
				}
				return state, nil
			}, run: func(ctx context.Context, r psVoicemailRequest) (psVoicemailResult, error) {
				if r.Action != "restore" || r.Snapshot == nil || !r.Snapshot.valid(snapshot.Tenant, snapshot.App) {
					t.Fatal("wrong PS recovery binding")
				}
				if !state.same(snapshot.Original) && !state.same(snapshot.Expected) {
					return psVoicemailResult{}, lab.ErrUnresolved
				}
				calls++
				state = snapshot.Original
				if loseRestoreReceipt {
					loseRestoreReceipt = false
					return psVoicemailResult{}, lab.ErrUnresolved
				}
				return psVoicemailResult{Success: true, Stage: "complete", Category: "other", Pair: &state}, nil
			}}
			journal, err = lab.OpenJournal(path, binding)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := journal.Recover(t.Context(), map[string]lab.Handler{psVoicemailKind: handler}); !errors.Is(err, lab.ErrCleanup) {
				t.Fatal("lost restore receipt must retain journal")
			}
			if err := journal.Close(); err != nil {
				t.Fatal(err)
			}
			journal, err = lab.OpenJournal(path, binding)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = journal.Close() }()
			cancelled, cancel := context.WithCancel(t.Context())
			cancel()
			if _, err := journal.Recover(cancelled, map[string]lab.Handler{psVoicemailKind: handler}); !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled cleanup must retain journal")
			}
			if _, err := journal.Recover(context.WithoutCancel(cancelled), map[string]lab.Handler{psVoicemailKind: handler}); err != nil {
				t.Fatal("fresh cleanup could not verify original pair")
			}
			if calls != 2 || !state.same(snapshot.Original) {
				t.Fatal("original complete projection not restored")
			}
		})
	}
}

func TestUnitPowerShellVoicemailRecoveryRejectsForeignStateAndMalformedSnapshots(t *testing.T) {
	snapshot := psControlSnapshot(t, `"https://example.invalid/Original"`)
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	nullSnapshot := psControlSnapshot(t, `null`)
	nullRaw, err := json.Marshal(nullSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		raw    []byte
		target string
		state  psVoicemailPair
	}{
		{"null-uri-cannot-be-restored-by-string-setter", nullRaw, "Global", nullSnapshot.Expected},
		{"foreign-uri", raw, "Global", psVoicemailPair{Enabled: snapshot.Expected.Enabled, URI: json.RawMessage(`"https://example.invalid/Foreign"`)}},
		{"missing-boolean", []byte(`{}`), "Global", snapshot.Expected},
		{"missing-uri", []byte(`{"version":1,"identity":"Global"}`), "Global", snapshot.Expected},
		{"wrong-target", raw, "Other", snapshot.Expected},
		{"trailing-data", append(append([]byte{}, raw...), []byte(` {}`)...), "Global", snapshot.Expected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			handler := psVoicemailCleanup{tenant: snapshot.Tenant, app: snapshot.App, read: func(context.Context) (psVoicemailPair, error) { return tc.state, nil }, run: func(context.Context, psVoicemailRequest) (psVoicemailResult, error) {
				calls++
				return psVoicemailResult{}, nil
			}}
			if !errors.Is(handler.Restore(t.Context(), lab.Entry{ResourceID: tc.target, Snapshot: tc.raw}), lab.ErrUnresolved) || calls != 0 {
				t.Fatal("unsafe PS recovery was attempted")
			}
		})
	}
	for _, change := range []func(*psVoicemailSnapshot){func(s *psVoicemailSnapshot) { s.Version = 2 }, func(s *psVoicemailSnapshot) { s.App = s.Tenant }, func(s *psVoicemailSnapshot) { s.Tenant = s.App }, func(s *psVoicemailSnapshot) { s.Original.Enabled = nil }, func(s *psVoicemailSnapshot) { s.Original.URI = nil }, func(s *psVoicemailSnapshot) { s.Expected.URI = json.RawMessage(`null`) }, func(s *psVoicemailSnapshot) { s.Expected.Enabled = s.Original.Enabled }} {
		changed := snapshot
		change(&changed)
		if changed.valid(snapshot.Tenant, snapshot.App) {
			t.Fatal("malformed or foreign complete snapshot accepted")
		}
	}
}

func TestUnitPowerShellVoicemailPublicControlScriptOffline(t *testing.T) {
	_, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("PowerShell offline script checks unavailable")
	}
	command := exec.CommandContext(t.Context(), "pwsh", "-NoProfile", "-NonInteractive", "-File", "testdata/ps_control_offline.ps1", "-ControlPath", "../oracle/control-voicemail-validation.ps1")
	var output labkit.OracleBuffer
	command.Stdout = &output
	command.Stderr = io.Discard
	defer func() { clear(output.Data) }()
	if command.Run() != nil || output.Exceeded {
		t.Fatal("offline public PS control semantics failed")
	}
	var value struct {
		Success bool `json:"success"`
		Cases   int  `json:"cases"`
	}
	if !strictPSVoicemail(output.Data, &value) || !value.Success || value.Cases != 7 {
		t.Fatal("offline PS control proof incomplete")
	}
}

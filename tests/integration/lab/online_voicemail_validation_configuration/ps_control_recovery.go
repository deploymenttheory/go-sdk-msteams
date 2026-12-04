package onlinevoicemailvalidationconfigurationacc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
)

const psVoicemailKind = "voicemail-ps-set-control"

type psVoicemailPair struct {
	Enabled *bool           `json:"enabled"`
	URI     json.RawMessage `json:"uri"`
}

func (p psVoicemailPair) valid() bool {
	var uri *string
	return p.Enabled != nil && len(p.URI) > 0 && json.Unmarshal(p.URI, &uri) == nil
}
func (p psVoicemailPair) nullURI() bool {
	var uri *string
	return json.Unmarshal(p.URI, &uri) == nil && uri == nil
}
func (p psVoicemailPair) same(other psVoicemailPair) bool {
	if !p.valid() || !other.valid() || *p.Enabled != *other.Enabled {
		return false
	}
	var a, b *string
	if json.Unmarshal(p.URI, &a) != nil || json.Unmarshal(other.URI, &b) != nil {
		return false
	}
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

type psVoicemailSnapshot struct {
	Version  int             `json:"version"`
	Tenant   string          `json:"tenant_id"`
	App      string          `json:"app_id"`
	Identity string          `json:"identity"`
	Original psVoicemailPair `json:"original"`
	Expected psVoicemailPair `json:"expected"`
}

func (s psVoicemailSnapshot) valid(tenant, app string) bool {
	return s.Version == 1 && s.Identity == "Global" && labkit.DirectoryID.MatchString(s.Tenant) && labkit.DirectoryID.MatchString(s.App) && strings.EqualFold(s.Tenant, tenant) && strings.EqualFold(s.App, app) && s.Original.valid() && s.Expected.valid() && *s.Original.Enabled != *s.Expected.Enabled && psVoicemailPair{Enabled: s.Original.Enabled, URI: s.Expected.URI}.same(s.Original)
}

type psVoicemailRequest struct {
	Action   string               `json:"action"`
	Tenant   string               `json:"tenant_id"`
	App      string               `json:"app_id"`
	Identity string               `json:"identity"`
	Snapshot *psVoicemailSnapshot `json:"snapshot"`
}
type psVoicemailResult struct {
	Success      bool             `json:"success"`
	Stage        string           `json:"stage"`
	Status       int              `json:"status"`
	Category     string           `json:"category"`
	PolicyRPCode int              `json:"policy_rp_code"`
	AADSTSCode   int              `json:"aadsts_code"`
	IDXCode      int              `json:"idx_code"`
	Pair         *psVoicemailPair `json:"pair"`
}

func strictPSVoicemail(raw []byte, value any) bool {
	if len(raw) == 0 || len(raw) > labkit.MaxOracleBytes {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(value) == nil && d.Decode(new(any)) == io.EOF
}

func runPSVoicemail(ctx context.Context, request psVoicemailRequest) (psVoicemailResult, error) {
	var result psVoicemailResult
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	if request.Identity != "Global" || !labkit.DirectoryID.MatchString(request.Tenant) || !labkit.DirectoryID.MatchString(request.App) {
		return result, lab.ErrUnresolved
	}
	if request.Action != "read" && (request.Snapshot == nil || !request.Snapshot.valid(request.Tenant, request.App)) {
		return result, lab.ErrUnresolved
	}
	input, err := json.Marshal(request)
	if err != nil {
		return result, lab.ErrUnresolved
	}
	defer clear(input)
	command := labkit.OracleCommand(ctx, "control-voicemail-validation.ps1")
	command.WaitDelay = time.Second
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "TMP", "TEMP", "LANG", "DOTNET_ROOT", "SystemRoot", "WINDIR", "PSModuleAnalysisCachePath", "MSTEAMS_LAB_MODULE_PATH", "MSTEAMS_LAB_IDENTITY_FILE"} {
		if v, ok := os.LookupEnv(key); ok {
			command.Env = append(command.Env, key+"="+v)
		}
	}
	command.Env = append(command.Env, "MSTEAMS_LAB_PS_VOICEMAIL_CONTROL=1", "MSTEAMS_LAB_AUTH_METHOD=certificate")
	var output labkit.OracleBuffer
	defer func() { clear(output.Data) }()
	command.Stdin = bytes.NewReader(input)
	command.Stdout = &output
	command.Stderr = io.Discard
	if command.Run() != nil || output.Exceeded || !strictPSVoicemail(output.Data, &result) {
		return psVoicemailResult{}, labkit.ErrOracle
	}
	validStage := false
	for _, s := range []string{"module", "identity", "authentication", "metadata", "read", "precondition", "set", "confirmation", "complete"} {
		validStage = validStage || result.Stage == s
	}
	validCategory := false
	for _, s := range []string{"other", "authorization", "read-only", "licence", "feature-flag", "invalid-field", "token", "unsupported-null-binding"} {
		validCategory = validCategory || result.Category == s
	}
	if !validStage || !validCategory || result.Status != 0 && (result.Status < 100 || result.Status > 599) || result.PolicyRPCode != 0 && result.PolicyRPCode != 40003 && result.PolicyRPCode != 40301 || result.AADSTSCode != 0 && (result.AADSTSCode < 10000 || result.AADSTSCode > 99999999) || result.IDXCode < 0 || result.IDXCode > 99999 || result.Success && (result.Stage != "complete" || result.Pair == nil || !result.Pair.valid()) {
		return psVoicemailResult{}, labkit.ErrOracle
	}
	if !result.Success {
		return result, lab.ErrUnresolved
	}
	return result, nil
}

type psVoicemailCleanup struct {
	tenant, app string
	run         func(context.Context, psVoicemailRequest) (psVoicemailResult, error)
	read        func(context.Context) (psVoicemailPair, error)
}

func (psVoicemailCleanup) Resolve(context.Context, lab.Entry) (string, error) {
	return "", lab.ErrUnresolved
}
func (psVoicemailCleanup) Delete(context.Context, lab.Entry) error { return lab.ErrUnresolved }
func (h psVoicemailCleanup) Restore(ctx context.Context, entry lab.Entry) error {
	var snapshot psVoicemailSnapshot
	if entry.ResourceID != "Global" || !strictPSVoicemail(entry.Snapshot, &snapshot) || !snapshot.valid(h.tenant, h.app) || h.run == nil || h.read == nil {
		return lab.ErrUnresolved
	}
	current, err := h.read(ctx)
	if err != nil {
		return err
	}
	if !current.same(snapshot.Original) && !current.same(snapshot.Expected) {
		return lab.ErrUnresolved
	}
	if snapshot.Original.nullURI() && !current.same(snapshot.Original) {
		return lab.ErrUnresolved
	}
	result, err := h.run(ctx, psVoicemailRequest{Action: "restore", Tenant: h.tenant, App: h.app, Identity: "Global", Snapshot: &snapshot})
	if err != nil {
		return err
	}
	if result.Pair == nil || !result.Pair.same(snapshot.Original) {
		return lab.ErrUnresolved
	}
	return labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
		v, err := h.read(ctx)
		return err == nil && v.same(snapshot.Original), err
	})
}

func psVoicemailHandler(sdk *msteams.Client) psVoicemailCleanup {
	info, _ := sdk.SessionInfo()
	return psVoicemailCleanup{tenant: info.TenantID, app: info.IdentityID, run: runPSVoicemail, read: func(ctx context.Context) (psVoicemailPair, error) {
		v, _, err := sdk.TeamsAdminAPI.OnlineVoicemailValidationConfigurations.GetByIdentity(ctx, "Global")
		if err != nil {
			return psVoicemailPair{}, err
		}
		if v == nil || v.Identity == nil || *v.Identity != "Global" {
			return psVoicemailPair{}, lab.ErrUnresolved
		}
		var enabled *bool
		if json.Unmarshal(v.RawFields["AudioFileValidationEnabled"], &enabled) != nil {
			return psVoicemailPair{}, lab.ErrUnresolved
		}
		p := psVoicemailPair{Enabled: enabled, URI: append(json.RawMessage(nil), v.RawFields["AudioFileValidationUri"]...)}
		if !p.valid() {
			return psVoicemailPair{}, lab.ErrUnresolved
		}
		return p, nil
	}}
}

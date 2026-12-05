package callintegration

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	audio "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/audio_prompts"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	hold "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_call_hold_policy"
	audioacc "github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/audio_prompts"
	"github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/internal/labkit"
	holdacc "github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/teams_call_hold_policy"
	"github.com/go-resty/resty/v2"
)

func audioHoldOracle(t *testing.T, ctx context.Context, script string, request any, selectors ...string) []byte {
	t.Helper()
	input, err := json.Marshal(request)
	if err != nil {
		t.Fatal("invalid audio/hold oracle request")
	}
	defer clear(input)
	cmd := labkit.OracleCommand(ctx, script)
	cmd.WaitDelay = time.Second
	cmd.Env = []string{}
	for _, key := range []string{"PATH", "HOME", "TMPDIR", "TMP", "TEMP", "LANG", "DOTNET_ROOT", "SystemRoot", "WINDIR", "PSModuleAnalysisCachePath", "MSTEAMS_LAB_AUTH_METHOD", "MSTEAMS_LAB_MODULE_PATH", "MSTEAMS_LAB_IDENTITY_FILE"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	cmd.Env = append(cmd.Env, "MSTEAMS_LAB_READ_ONLY=1", "MSTEAMS_LAB_POWERSHELL_ORACLE=1")
	cmd.Env = append(cmd.Env, selectors...)
	var output labkit.OracleBuffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(input), &output, io.Discard
	if cmd.Run() != nil || output.Exceeded {
		clear(output.Data)
		t.Fatal("pinned audio/hold read failed; no output retained")
	}
	return output.Data
}

func strictAudioHoldJSON(raw []byte, target any) bool {
	if len(raw) > labkit.MaxOracleBytes {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(target) != nil {
		return false
	}
	var extra any
	return d.Decode(&extra) == io.EOF
}

func compareAudioHoldPolicy(t *testing.T, ctx context.Context, tenant, identity string, value *hold.Policy) {
	t.Helper()
	raw := audioHoldOracle(t, ctx, "read-call-hold-policy.ps1", map[string]string{"tenant_id": tenant, "identity": identity})
	defer clear(raw)
	if !matchesAudioHoldPolicy(raw, tenant, identity, value) {
		t.Fatal("pinned policy projection differs from SDK audio/hold projection")
	}
	t.Log("PowerShell 8.1.0 / Go audio-call-hold parity: passed")
}

func matchesAudioHoldPolicy(raw []byte, tenant, identity string, value *hold.Policy) bool {
	var observed struct {
		Success  bool                       `json:"success"`
		Tenant   string                     `json:"tenant_id"`
		Identity string                     `json:"identity"`
		Settings map[string]json.RawMessage `json:"settings"`
	}
	if value == nil || value.Identity == nil || !labkit.SamePolicyName(*value.Identity, identity) || !strictAudioHoldJSON(raw, &observed) || !observed.Success || !strings.EqualFold(observed.Tenant, tenant) || !labkit.SamePolicyName(observed.Identity, identity) || len(observed.Settings) != 4 {
		return false
	}
	for name, expected := range map[string]*string{"Description": value.Description, "AudioFileId": value.AudioFileID, "StreamingSourceUrl": value.StreamingSourceURL, "StreamingSourceAuthType": value.StreamingSourceAuthType} {
		raw, ok := observed.Settings[name]
		var actual *string
		if !ok || json.Unmarshal(raw, &actual) != nil || !reflect.DeepEqual(actual, expected) {
			return false
		}
	}
	return true
}

func compareAudioHoldFile(t *testing.T, ctx context.Context, filename, id string, content []byte, deleted bool) {
	t.Helper()
	selectors := []string{"MSTEAMS_LAB_AUDIO_FIXTURE=" + filename, "MSTEAMS_LAB_AUDIO_ID=" + id}
	if deleted {
		selectors = append(selectors, "MSTEAMS_LAB_AUDIO_METADATA_ONLY=1")
	}
	raw := audioHoldOracle(t, ctx, "read-audio-file.ps1", nil, selectors...)
	defer clear(raw)
	var observed struct {
		Success     bool   `json:"success"`
		FileName    string `json:"file_name"`
		Application string `json:"application_id"`
		Deleted     *bool  `json:"marked_for_deletion"`
		Hash        string `json:"content_sha256"`
	}
	sum := sha256.Sum256(content)
	expectedHash := hex.EncodeToString(sum[:])
	if deleted {
		expectedHash = ""
	}
	if !strictAudioHoldJSON(raw, &observed) || !observed.Success || observed.FileName != filename || observed.Application != audio.TenantGlobal || observed.Deleted == nil || *observed.Deleted != deleted || observed.Hash != expectedHash {
		t.Fatal("pinned audio projection differs from SDK audio/hold projection")
	}
	t.Log("PowerShell 8.1.0 / Go audio-call-hold parity: passed")
}

func ownedHoldAudio(value *audio.AudioFile, filename, id string, deleted bool) bool {
	return value != nil && value.ID != nil && *value.ID == id && regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id) && value.ApplicationID != nil && *value.ApplicationID == audio.TenantGlobal && value.OriginalFilename != nil && *value.OriginalFilename == filename && value.MarkedForDeletion() == deleted
}

// TestAccAudioCallHoldComposition uploads TenantGlobal audio and creates only an
// unassigned owned policy. Persistent dependencies protect the audio even after
// interruption or a lost policy create receipt. No account or assignment changes.
func TestAccAudioCallHoldComposition(t *testing.T) {
	cfg, err := lab.Load()
	if err != nil {
		t.Fatal("invalid audio/hold lab configuration")
	}
	if err := cfg.Require(lab.Mutation); errors.Is(err, lab.ErrDisabled) {
		t.Skip("audio/hold composition requires explicit mutation opt-in and private journaling")
	} else if err != nil {
		t.Fatal(err)
	}
	if !labkit.OracleEnabled(t) {
		t.Fatal("audio/hold composition requires the pinned oracle before writes")
	}
	sdk, binding, _ := labkit.SDKClient(t)
	tenant, _, ok := strings.Cut(binding, "|")
	if !ok {
		t.Fatal("tenant binding unavailable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), cfg.Timeout)
	defer cancel()
	files, policies := sdk.TeamsAdminAPI.AudioFiles, sdk.TeamsAdminAPI.TeamsCallHoldPolicies
	global, _, err := policies.GetByIdentity(ctx, "Global")
	if err != nil {
		t.Fatal("audio/hold read prerequisite failed")
	}
	compareAudioHoldPolicy(t, ctx, tenant, "Global", global)
	t.Log("audio-call-hold prewrite comparison: passed")
	journal, err := lab.NewJournal(cfg.JournalDirectory, binding)
	if err != nil {
		t.Fatal("private audio/hold journal unavailable")
	}
	handlers := audioacc.RecoveryHandlers(sdk)
	for kind, handler := range holdacc.RecoveryHandlers(sdk) {
		handlers[kind] = handler
	}
	t.Cleanup(func() {
		cleanupCtx, stop := context.WithTimeout(context.WithoutCancel(t.Context()), cfg.Timeout)
		defer stop()
		if _, err := journal.Recover(cleanupCtx, handlers); err != nil {
			t.Error("audio/hold recovery unresolved; journal retained")
		}
		if err := journal.Close(); err != nil {
			t.Error("audio/hold journal close failed")
		}
	})
	audioName, err := journal.FixtureName("audio")
	if err != nil {
		t.Fatal(err)
	}
	policyName, err := journal.FixtureName("call-hold-policy")
	if err != nil {
		t.Fatal(err)
	}
	audioEntry, err := journal.PlanCreate("audio-file", audioName)
	if err != nil {
		t.Fatal("audio upload intent not journaled")
	}
	filename := audioName + ".wav"
	replacements := map[string]string{audioName: "msteams-sdk-fixture-audio", policyName: "msteams-sdk-fixture-call-hold-policy"}
	capture := func(service, name string, response *resty.Response) {
		t.Helper()
		labkit.WriteResponseFixtureWhen(t, os.Getenv("MSTEAMS_LAB_CAPTURE_AUDIO_HOLD_FIXTURES") == "1", service, "audio_hold_"+name, response, replacements)
	}
	created, response, err := files.Create(ctx, audio.ImportRequest{ApplicationID: audio.TenantGlobal, FileName: filename, Content: labkit.SilentWAV()})
	if created != nil && created.ID != nil {
		replacements[*created.ID] = "00000000000040008000000000000001"
	}
	capture("audio_prompts", "import", response)
	if err != nil || created == nil || created.ID == nil || !ownedHoldAudio(created, filename, *created.ID, false) {
		t.Fatal("audio/hold upload failed; journal retained")
	}
	id := *created.ID
	if err := journal.Applied(audioEntry, id); err != nil {
		t.Fatal("audio receipt not journaled")
	}
	read, response, err := files.GetByID(ctx, audio.TenantGlobal, id, nil)
	capture("audio_prompts", "get", response)
	if err != nil || !ownedHoldAudio(read, filename, id, false) {
		t.Fatal("audio/hold upload independent read failed")
	}
	content, _, err := files.GetContentByID(ctx, audio.TenantGlobal, id)
	if err != nil || len(content) < 44 || !bytes.Equal(content[:4], []byte("RIFF")) || !bytes.Equal(content[8:12], []byte("WAVE")) {
		t.Fatal("audio/hold stored WAV export failed")
	}
	compareAudioHoldFile(t, ctx, filename, id, content, false)
	policyEntry, err := journal.PlanCreateWithDependencies("call-hold-policy", policyName, audioEntry)
	if err != nil {
		t.Fatal("dependent policy intent not journaled")
	}
	initial := "SDK lab non-default initial description"
	_, response, err = policies.CreateByIdentity(ctx, policyName, hold.CreateRequest{Settings: hold.Settings{Description: policy.Set(initial), AudioFileID: policy.Set(id)}})
	capture("teams_call_hold_policy", "create", response)
	if err != nil {
		t.Fatal("audio/hold policy create failed; dependent journal retained")
	}
	var value *hold.Policy
	observe := func(description string, original *hold.Policy, label string) {
		t.Helper()
		if err := labkit.ObserveUntil(ctx, func(ctx context.Context) (bool, error) {
			read, response, err := policies.GetByIdentity(ctx, policyName)
			capture("teams_call_hold_policy", label, response)
			if labkit.IsHTTP(err, 404) {
				return false, nil
			}
			if err != nil {
				return false, err
			}
			matched := read != nil && read.Identity != nil && labkit.SamePolicyName(*read.Identity, policyName) && read.Description != nil && *read.Description == description && read.AudioFileID != nil && *read.AudioFileID == id
			if original != nil {
				matched = matched && reflect.DeepEqual(read.StreamingSourceURL, original.StreamingSourceURL) && reflect.DeepEqual(read.StreamingSourceAuthType, original.StreamingSourceAuthType)
			}
			if matched {
				value = read
			}
			return matched, nil
		}); err != nil {
			t.Fatal("audio/hold policy read or preserved audio reference did not converge")
		}
	}
	observe(initial, nil, "created_get")
	if err := journal.Applied(policyEntry, *value.Identity); err != nil {
		t.Fatal("dependent policy receipt not journaled")
	}
	compareAudioHoldPolicy(t, ctx, tenant, policyName, value)
	t.Log("audio-call-hold returned identity create/read: passed")
	original := value
	updated := "SDK lab non-default updated description"
	_, response, err = policies.UpdateByIdentity(ctx, policyName, hold.UpdateRequest{Settings: hold.Settings{Description: policy.Set(updated)}})
	capture("teams_call_hold_policy", "update", response)
	if err != nil {
		t.Fatal("audio/hold sparse description update failed")
	}
	observe(updated, original, "updated_get")
	compareAudioHoldPolicy(t, ctx, tenant, policyName, value)
	t.Log("audio-call-hold sparse update preserves audio: passed")
	if _, err := journal.Recover(ctx, handlers); err != nil {
		t.Fatal("audio/hold ordered cleanup failed; journal retained")
	}
	_, response, err = policies.GetByIdentity(ctx, policyName)
	capture("teams_call_hold_policy", "deleted_get", response)
	if !labkit.IsHTTP(err, 404) {
		t.Fatal("audio/hold policy independent absence not confirmed")
	}
	listed, _, err := policies.List(ctx)
	if err != nil {
		t.Fatal("audio/hold policy absence list failed")
	}
	for _, item := range listed {
		if item == nil || item.Identity == nil || labkit.SamePolicyName(*item.Identity, policyName) {
			t.Fatal("audio/hold policy absence list ambiguous")
		}
	}
	t.Log("audio-call-hold policy independent absence: passed")
	read, response, err = files.GetByID(ctx, audio.TenantGlobal, id, nil)
	capture("audio_prompts", "deleted_get", response)
	if err != nil || !ownedHoldAudio(read, filename, id, true) {
		t.Fatal("audio/hold owned audio soft deletion not independently confirmed")
	}
	compareAudioHoldFile(t, ctx, filename, id, content, true)
	t.Log("audio-call-hold audio soft deletion: passed")
	t.Log("audio-call-hold dependency cleanup: passed")
}

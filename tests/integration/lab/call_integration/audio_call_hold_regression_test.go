package callintegration

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	audio "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/audio_prompts"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	hold "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_call_hold_policy"
	audioacc "github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/audio_prompts"
	holdacc "github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/teams_call_hold_policy"
)

const holdPath = "/Skype.Policy/configurations/TeamsCallHoldPolicy"

func holdExchange(method, path, command, body string, status int, reply string) testutil.Exchange {
	headers := http.Header{"MPACmdlet": {"true"}, "X-MS-CmdletName": {command}}
	headers[http.CanonicalHeaderKey("X-MS-Target-Uri")] = nil
	var raw json.RawMessage
	if body != "" {
		raw = json.RawMessage(body)
		headers.Set("Content-Type", "application/json; charset=utf-8")
	}
	return testutil.Exchange{Request: testutil.WireRequest{Method: method, URL: origin + path, Audience: auth.TeamsAdminAudience, Headers: headers, JSON: raw}, Reply: testutil.Reply{Status: status, Headers: http.Header{"Content-Type": {"application/json"}}, Body: []byte(reply)}}
}

func audioHoldFixtures(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile("testdata/audio_call_hold.json")
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]json.RawMessage
	if json.Unmarshal(raw, &result) != nil {
		t.Fatal("invalid synthetic audio/hold fixture")
	}
	return result
}

func TestUnitAudioIdentitySurvivesCallHoldCreateAndSparseUpdate(t *testing.T) {
	t.Parallel()
	f := audioHoldFixtures(t)
	run(t, "owned-audio-call-hold", []testutil.Exchange{
		exchange("GET", "/Teams.MediaStorage/audiofile/TenantGlobal/"+mediaID, "Get-CsOnlineAudioFile", "", 200, string(f["audio"])),
		holdExchange("POST", holdPath, "New-CsTeamsCallHoldPolicy", `{"Identity":"owned-policy","Description":"initial","AudioFileId":"`+mediaID+`"}`, 201, ""),
		holdExchange("GET", holdPath+"/configuration/owned-policy", "Get-CsTeamsCallHoldPolicy", "", 200, string(f["created"])),
		holdExchange("GET", holdPath+"/configuration/owned-policy", "Set-CsTeamsCallHoldPolicy", "", 200, string(f["created"])),
		holdExchange("PATCH", holdPath+"/configuration/owned-policy", "Set-CsTeamsCallHoldPolicy", `{"Identity":"Tag:owned-policy","Description":"updated"}`, 200, ""),
		holdExchange("GET", holdPath+"/configuration/owned-policy", "Get-CsTeamsCallHoldPolicy", "", 200, string(f["updated"])),
	}, func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		file, _, err := sdk.TeamsAdminAPI.AudioFiles.GetByID(ctx, audio.TenantGlobal, mediaID, nil)
		if err != nil {
			return testutil.Observation{Err: err}
		}
		service := sdk.TeamsAdminAPI.TeamsCallHoldPolicies
		receipt, response, err := service.CreateByIdentity(ctx, "owned-policy", hold.CreateRequest{Settings: hold.Settings{Description: policy.Set("initial"), AudioFileID: policy.Set(*file.ID)}})
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if receipt != nil || response == nil || response.StatusCode() != 201 {
			t.Fatal("empty successful create receipt was invented or lost")
		}
		before, _, err := service.GetByIdentity(ctx, "owned-policy")
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if before.AudioFileID == nil || *before.AudioFileID != *file.ID {
			t.Fatal("returned audio ID lost through policy create/read")
		}
		result, _, err := service.UpdateByIdentity(ctx, "owned-policy", hold.UpdateRequest{Settings: hold.Settings{Description: policy.Set("updated")}})
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if result == nil || !result.PatchInvoked || !result.HTTPAccepted {
			t.Fatal("sparse update receipt lost")
		}
		after, _, err := service.GetByIdentity(ctx, "owned-policy")
		if err != nil {
			return testutil.Observation{Err: err}
		}
		if after.AudioFileID == nil || *after.AudioFileID != *file.ID || after.Description == nil || *after.Description != "updated" || after.StreamingSourceAuthType == nil || *after.StreamingSourceAuthType != "AzureAD" || after.StreamingSourceURL != nil {
			t.Fatal("sparse update lost audio or omitted fields")
		}
		return testutil.Observation{}
	})
}

// Use the actual registered handlers after reopening a persisted journal. A lost
// create receipt and an unsuccessful DELETE must both retain the parent audio.
func TestUnitAudioCallHoldReopenedRecoveryDependency(t *testing.T) {
	for _, scenario := range []string{"lost-create-read-denied", "cleanup-denied", "lost-create-found", "confirmed-absent"} {
		t.Run(scenario, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "private")
			j, err := lab.NewJournal(directory, "fixture")
			if err != nil {
				t.Fatal(err)
			}
			audioName, err := j.FixtureName("audio")
			if err != nil {
				t.Fatal(err)
			}
			policyName, err := j.FixtureName("call-hold-policy")
			if err != nil {
				t.Fatal(err)
			}
			parent, err := j.PlanCreate("audio-file", audioName)
			if err != nil {
				t.Fatal(err)
			}
			if err := j.Applied(parent, mediaID); err != nil {
				t.Fatal(err)
			}
			_, err = j.PlanCreateWithDependencies("call-hold-policy", policyName, parent)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(directory, j.FileName())
			if err := j.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := lab.OpenJournal(path, "fixture")
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := reopened.Close(); err != nil {
					t.Error(err)
				}
			}()
			f := audioHoldFixtures(t)
			policyJSON := strings.ReplaceAll(string(f["created"]), "owned-policy", policyName)
			steps := []testutil.Exchange{}
			denied := scenario == "lost-create-read-denied" || scenario == "cleanup-denied"
			listReply := "[]"
			if scenario == "cleanup-denied" || scenario == "lost-create-found" {
				listReply = "[" + policyJSON + "]"
			}
			steps = append(steps, holdExchange("GET", holdPath, "Get-CsTeamsCallHoldPolicy", "", 200, listReply))
			switch scenario {
			case "lost-create-read-denied":
				steps = append(steps, holdExchange("GET", holdPath+"/configuration/"+policyName, "Get-CsTeamsCallHoldPolicy", "", 403, string(f["denied"])))
			case "confirmed-absent":
				steps = append(steps, holdExchange("GET", holdPath+"/configuration/"+policyName, "Get-CsTeamsCallHoldPolicy", "", 404, `{}`))
			default:
				status, reply := 200, ""
				if scenario == "cleanup-denied" {
					status, reply = 403, string(f["denied"])
				}
				steps = append(steps, holdExchange("DELETE", holdPath+"/configuration/Tag%3A"+policyName, "Remove-CsTeamsCallHoldPolicy", `{"Identity":"Tag:`+policyName+`"}`, status, reply))
				if !denied {
					steps = append(steps, holdExchange("GET", holdPath+"/configuration/Tag%3A"+policyName, "Get-CsTeamsCallHoldPolicy", "", 404, `{}`), holdExchange("GET", holdPath, "Get-CsTeamsCallHoldPolicy", "", 200, "[]"))
				}
			}
			if !denied {
				owned := strings.ReplaceAll(string(f["audio"]), "owned.wav", audioName+".wav")
				var deleted map[string]any
				if json.Unmarshal([]byte(owned), &deleted) != nil {
					t.Fatal("invalid audio fixture")
				}
				deleted["DeletionTimestampOffset"] = "2026-12-04T00:00:00Z"
				deletedRaw, _ := json.Marshal(deleted)
				item := "/Teams.MediaStorage/audiofile/TenantGlobal/" + mediaID
				steps = append(steps, discovery(t), exchange("GET", item, "Get-CsOnlineAudioFile", "", 200, owned), exchange("DELETE", item, "Remove-CsOnlineAudioFile", "", 204, ""), exchange("GET", item, "Get-CsOnlineAudioFile", "", 200, string(deletedRaw)))
			}
			result, runErr := testutil.Run(t.Context(), testutil.Case{Name: "reopened-audio-hold-" + scenario, Steps: steps, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
				handlers := audioacc.RecoveryHandlers(sdk)
				for kind, h := range holdacc.RecoveryHandlers(sdk) {
					handlers[kind] = h
				}
				results, err := reopened.Recover(ctx, handlers)
				if len(results) != 2 || (err != nil) != denied {
					t.Fatal("reopened dependency outcome incorrect")
				}
				for _, result := range results {
					if (result.Outcome == "cleaned") == denied {
						t.Fatal("dependent recovery did not retain or clean both entries")
					}
				}
				return testutil.Observation{}
			}})
			if runErr != nil || !result.Passed() {
				t.Fatalf("reopened recovery wire mismatch: %v %+v", runErr, result.Differences())
			}
		})
	}
}

func TestUnitAudioCallHoldOracleRejectsWrongIdentityOrIncompleteSettings(t *testing.T) {
	t.Parallel()
	f := audioHoldFixtures(t)
	var value hold.Policy
	if json.Unmarshal(f["created"], &value) != nil {
		t.Fatal("invalid policy fixture")
	}
	complete := `{"success":true,"tenant_id":"fixture-tenant","identity":"Tag:owned-policy","settings":{"Description":"initial","AudioFileId":"` + mediaID + `","StreamingSourceUrl":null,"StreamingSourceAuthType":"AzureAD"}}`
	if !matchesAudioHoldPolicy([]byte(complete), "fixture-tenant", "owned-policy", &value) {
		t.Fatal("complete projection rejected")
	}
	for _, raw := range []string{strings.Replace(complete, "fixture-tenant", "other", 1), strings.Replace(complete, `"identity":"Tag:owned-policy"`, `"identity":"Global"`, 1), strings.Replace(complete, `"StreamingSourceUrl":null,`, "", 1), strings.Replace(complete, `"AudioFileId":"`+mediaID+`"`, `"AudioFileId":true`, 1), complete + `{}`, strings.Replace(complete, `"AudioFileId":"`+mediaID+`"`, `"AudioFileId":"different"`, 1)} {
		if matchesAudioHoldPolicy([]byte(raw), "fixture-tenant", "owned-policy", &value) {
			t.Fatal("unbound or incomplete policy oracle accepted")
		}
	}
}

package callintegration

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
	"github.com/deploymenttheory/go-sdk-msteams/internal/testutil"
	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	aa "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/auto_attendants"
	sched "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/schedules"
	aaacc "github.com/deploymenttheory/go-sdk-msteams/tests/integration/lab/auto_attendants"
)

const importFixture = "msteams-sdk-aaaaaaaaaaaaaaaaaaaaaaaaaa-import-fixed"

func importScheduleJSON(name, associations string) string {
	return `{"Id":"` + scheduleID + `","Name":"` + name + `","Type":"Fixed","FixedSchedule":{"DateTimeRanges":[{"Start":"` + importStart + `","End":"` + importEnd + `"}]},"WeeklyRecurrentSchedule":null,"AssociatedConfigurationIds":` + associations + `}`
}

func importAAList(name, values string, skip int) testutil.Exchange {
	return exchange("GET", fmt.Sprintf("/Teams.VoiceApps/auto-attendants?ExcludeContent=True&First=2&Skip=%d&NameFilter=%s", skip, importAttendantName(name)), "Get-CsAutoAttendant", "", 200, `{"AutoAttendants":`+values+`}`)
}

func importScheduleList(name, values string, skip int) testutil.Exchange {
	return exchange("GET", fmt.Sprintf("/Teams.VoiceApps/schedules?ExcludeContent=False&First=2&Skip=%d&NameFilter=%s", skip, name), "Get-CsOnlineSchedule", "", 200, `{"Schedules":`+values+`}`)
}

func importRecoveryCase(t *testing.T, name string, steps []testutil.Exchange, want error, invoke func(context.Context, *msteams.Client) error) {
	t.Helper()
	result, err := testutil.Run(t.Context(), testutil.Case{Name: name, Steps: append([]testutil.Exchange{discovery(t)}, steps...), Want: testutil.Expected{Error: want}, Invoke: func(ctx context.Context, sdk *msteams.Client) testutil.Observation {
		return testutil.Observation{Err: invoke(ctx, sdk)}
	}})
	if err != nil || !result.Passed() {
		t.Fatalf("holiday recovery differs: %v %+v", err, result.Differences())
	}
}

func TestUnitHolidayImportResolutionRequiresCompleteUniqueOwnedSchedule(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"unique", "none", "null-list", "duplicate", "foreign-range", "full-page-then-owned", "repeated-page", "bounded-full-pages"} {
		t.Run(scenario, func(t *testing.T) {
			owned := importScheduleJSON(importFixture, `[]`)
			values := "[" + owned + "]"
			want := error(nil)
			switch scenario {
			case "none":
				values, want = `[]`, lab.ErrUnresolved
			case "null-list":
				values, want = `null`, client.ErrDecode
			case "duplicate":
				values, want = "["+owned+","+strings.ReplaceAll(owned, scheduleID, attendantID)+"]", lab.ErrUnresolved
			case "foreign-range":
				values, want = "["+strings.ReplaceAll(owned, importStart, "2029-01-01T00:00:00")+"]", lab.ErrUnresolved
			}
			steps := []testutil.Exchange{importAAList(importFixture, `[]`, 0)}
			if scenario == "full-page-then-owned" || scenario == "repeated-page" || scenario == "bounded-full-pages" {
				for page := 0; page < 4; page++ {
					values = fmt.Sprintf(`[{"Id":"00000000-0000-4000-8000-%012d","Name":"other-a"},{"Id":"00000000-0000-4000-8000-%012d","Name":"other-b"}]`, 10+page*2, 11+page*2)
					steps = append(steps, importScheduleList(importFixture, values, page*2))
					if scenario == "full-page-then-owned" {
						steps = append(steps, importScheduleList(importFixture, "["+owned+"]", 2))
						break
					}
					if scenario == "repeated-page" {
						steps = append(steps, importScheduleList(importFixture, values, 2))
						want = lab.ErrUnresolved
						break
					}
					want = lab.ErrUnresolved
				}
			} else {
				steps = append(steps, importScheduleList(importFixture, values, 0))
			}
			importRecoveryCase(t, scenario, steps, want, func(ctx context.Context, sdk *msteams.Client) error {
				handler := HolidayImportRecoveryHandlers(sdk)[importScheduleKind]
				id, err := handler.Resolve(ctx, lab.Entry{Fixture: importFixture})
				if want == nil && id != scheduleID {
					t.Fatal("owned imported schedule was not reconciled")
				}
				return err
			})
		})
	}
}

type holidayLostReplyTransport func(*http.Request) (*http.Response, error)

func (f holidayLostReplyTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUnitHolidayImportLostReplyAndPartialFailureRecoverDurableDependencies(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"lost-reply", "parent-delete-failed", "partial-row-failure"} {
		t.Run(scenario, func(t *testing.T) {
			const binding = "fixture-tenant|fixture-identity"
			directory := filepath.Join(t.TempDir(), "journals")
			journal, err := lab.NewJournal(directory, binding)
			if err != nil {
				t.Fatal(err)
			}
			name, err := journal.FixtureName("import-fixed")
			if err != nil {
				t.Fatal(err)
			}
			parent := importAttendantName(name)
			scheduleEntry, err := journal.PlanCreate(importScheduleKind, name)
			if err != nil {
				t.Fatal(err)
			}
			parentEntry, err := journal.PlanCreateWithDependencies("auto-attendant", parent, scheduleEntry)
			if err != nil || journal.Applied(parentEntry, attendantID) != nil {
				t.Fatal("dependency journal unavailable")
			}
			provider, err := auth.NewSuppliedTokenProvider(auth.Binding{TenantID: "fixture-tenant", IdentityID: "fixture-identity", Cloud: "commercial", Mode: auth.Application}, map[string]auth.Token{auth.TeamsAdminAudience: {AccessToken: "fixture-holiday-token", ExpiresAt: time.Now().Add(time.Hour)}})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(provider.Close)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var imported, parentDeleted, scheduleDeleted bool
			blocked := scenario == "parent-delete-failed"
			writes := 0
			discoveryBody := discovery(t).Reply.Body
			transport := holidayLostReplyTransport(func(request *http.Request) (*http.Response, error) {
				status, body := 200, ""
				path := request.URL.Path
				switch {
				case path == "/Teams.Tenant/serviceDiscovery":
					body = string(discoveryBody)
				case request.Method == "PUT" && path == "/Teams.VoiceApps/auto-attendants/"+attendantID+"/holidays":
					writes++
					raw, err := io.ReadAll(request.Body)
					var input struct {
						Records string `json:"SerializedHolidayRecords"`
					}
					if err != nil || json.Unmarshal(raw, &input) != nil || input.Records != base64.StdEncoding.EncodeToString(holidayCSV(name)) || request.Header.Get("X-MS-CmdletName") != "Import-CsAutoAttendantHolidays" {
						t.Error("holiday import native payload differs")
					}
					imported = true
					if scenario != "partial-row-failure" {
						cancel()
						return nil, io.ErrUnexpectedEOF
					}
					body = `{"ImportAutoAttendantHolidaysResult":{"ImportHolidayStatusRecords":[{"Name":"` + name + `","Succeeded":false}],"AutoAttendant":null}}`
				case request.Method == "DELETE" && path == "/Teams.VoiceApps/auto-attendants/"+attendantID:
					if blocked {
						status, body = 403, `{"code":"forbidden"}`
					} else {
						parentDeleted, status = true, 204
					}
				case path == "/Teams.VoiceApps/auto-attendants/"+attendantID:
					if parentDeleted {
						status, body = 404, `{"code":"100004"}`
					} else {
						body = `{"AutoAttendant":{"Id":"` + attendantID + `","Name":"` + parent + `"}}`
					}
				case path == "/Teams.VoiceApps/auto-attendants":
					if !parentDeleted || request.URL.Query().Get("NameFilter") != parent || request.URL.Query().Get("First") != "2" {
						t.Error("schedule recovery did not wait for bound parent deletion")
					}
					body = `{"AutoAttendants":[]}`
				case request.Method == "DELETE" && path == "/Teams.VoiceApps/schedules/"+scheduleID:
					if !parentDeleted || blocked {
						t.Error("dependent schedule deleted before parent absence")
					}
					scheduleDeleted, status = true, 204
				case path == "/Teams.VoiceApps/schedules/"+scheduleID:
					if scheduleDeleted {
						status, body = 404, `{"code":"100004"}`
					} else {
						body = `{"Schedule":` + importScheduleJSON(name, `[]`) + `}`
					}
				case path == "/Teams.VoiceApps/schedules":
					if request.URL.Query().Get("NameFilter") != name || request.URL.Query().Get("First") != "2" {
						t.Error("implicit schedule resolution lost its bound filter")
					}
					body = `{"Schedules":[]}`
					if imported && !scheduleDeleted {
						body = `{"Schedules":[` + importScheduleJSON(name, `[]`) + `]}`
					}
				default:
					t.Error("unexpected offline holiday import request")
					return nil, errors.New("unexpected offline holiday import request")
				}
				return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
			})
			sdk, err := msteams.NewClient(&auth.Config{Method: auth.ExternalProvider, TenantID: "fixture-tenant", IdentityID: "fixture-identity", Cloud: "commercial", TokenMode: auth.Application, Provider: provider}, msteams.WithHTTPClient(&http.Client{Transport: transport}))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = sdk.Close() })
			result, _, operationErr := sdk.TeamsAdminAPI.Schedules.ImportHolidays(ctx, attendantID, holidayCSV(name))
			if writes != 1 || importSucceeded(result, name) || (scenario != "partial-row-failure" && operationErr == nil) {
				t.Fatal("ambiguous or partially failed import was accepted/replayed")
			}
			if scenario == "partial-row-failure" && (operationErr != nil || result == nil || len(result.Statuses) != 1 || result.Statuses[0] == nil || result.Statuses[0].Succeeded == nil || *result.Statuses[0].Succeeded) {
				t.Fatal("HTTP 200 per-row failure was not preserved")
			}
			cancel()
			handlers := aaacc.RecoveryHandlers(sdk)
			for kind, handler := range HolidayImportRecoveryHandlers(sdk) {
				handlers[kind] = handler
			}
			if _, err := journal.Recover(ctx, handlers); !errors.Is(err, context.Canceled) || parentDeleted || scheduleDeleted {
				t.Fatal("canceled recovery changed resources")
			}
			file := filepath.Join(directory, journal.FileName())
			if journal.Close() != nil {
				t.Fatal("journal close failed")
			}
			journal, err = lab.OpenJournal(file, binding)
			if err != nil {
				t.Fatal("durable import recovery unavailable")
			}
			t.Cleanup(func() { _ = journal.Close() })
			cleanupCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer stop()
			if blocked {
				if _, err := journal.Recover(cleanupCtx, handlers); err == nil || scheduleDeleted {
					t.Fatal("failed parent deletion did not block schedule cleanup")
				}
				blocked = false
			}
			results, err := journal.Recover(cleanupCtx, handlers)
			if err != nil || len(results) != 2 || !parentDeleted || !scheduleDeleted {
				t.Fatal("fresh durable cleanup did not reconcile both owned resources")
			}
			for _, result := range results {
				if result.Outcome != "cleaned" {
					t.Fatal("owned import recovery remained unresolved")
				}
			}
		})
	}
}

func TestUnitHolidayImportCleanupRefusesForeignOrUncertainState(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"owned", "foreign-name", "foreign-range", "foreign-association", "unknown-associations", "parent-present", "parent-pagination-bound"} {
		t.Run(scenario, func(t *testing.T) {
			body := importScheduleJSON(importFixture, `[]`)
			want := error(lab.ErrUnresolved)
			steps := []testutil.Exchange{}
			switch scenario {
			case "parent-present":
				steps = append(steps, importAAList(importFixture, `[{"Id":"`+attendantID+`","Name":"`+importAttendantName(importFixture)+`"}]`, 0))
			case "parent-pagination-bound":
				for page := 0; page < 4; page++ {
					values := fmt.Sprintf(`[{"Id":"00000000-0000-4000-8000-%012d","Name":"other-a"},{"Id":"00000000-0000-4000-8000-%012d","Name":"other-b"}]`, 10+page*2, 11+page*2)
					steps = append(steps, importAAList(importFixture, values, page*2))
				}
			default:
				steps = append(steps, importAAList(importFixture, `[]`, 0))
				switch scenario {
				case "foreign-name":
					body = importScheduleJSON("foreign-fixed", `[]`)
				case "foreign-range":
					body = strings.ReplaceAll(body, importStart, "2029-01-01T00:00:00")
				case "foreign-association":
					body = importScheduleJSON(importFixture, `["`+attendantID+`"]`)
				case "unknown-associations":
					body = importScheduleJSON(importFixture, `null`)
				}
				steps = append(steps, exchange("GET", "/Teams.VoiceApps/schedules/"+scheduleID, "Get-CsOnlineSchedule", "", 200, `{"Schedule":`+body+`}`))
				if scenario == "owned" {
					want = nil
					steps = append(steps, exchange("DELETE", "/Teams.VoiceApps/schedules/"+scheduleID, "Remove-CsOnlineSchedule", "", 204, ""),
						exchange("GET", "/Teams.VoiceApps/schedules/"+scheduleID, "Get-CsOnlineSchedule", "", 404, `{"code":"100004"}`), importScheduleList(importFixture, `[]`, 0))
				}
			}
			importRecoveryCase(t, scenario, steps, want, func(ctx context.Context, sdk *msteams.Client) error {
				return HolidayImportRecoveryHandlers(sdk)[importScheduleKind].Delete(ctx, lab.Entry{Fixture: importFixture, ResourceID: scheduleID})
			})
		})
	}
}

func TestUnitHolidayImportRequiresBoundNoGreetingDisconnectFlow(t *testing.T) {
	t.Parallel()
	valid := `{"ApplicationInstances":[],"CallFlows":[{"Id":"` + flowID + `","Name":"` + importFixture + `","Greetings":[],"Menu":{"Prompts":[],"MenuOptions":[{"Action":"DisconnectCall","DtmfResponse":"Automatic"}]}}],"CallHandlingAssociations":[{"Type":"Holiday","Enabled":true,"ScheduleId":"` + scheduleID + `","CallFlowId":"` + flowID + `"}]}`
	for name, raw := range map[string]string{
		"valid": valid, "foreign-name": strings.ReplaceAll(valid, importFixture, "foreign"),
		"wrong-link":       strings.Replace(valid, `"CallFlowId":"`+flowID+`"`, `"CallFlowId":"`+attendantID+`"`, 1),
		"missing-schedule": strings.Replace(valid, `"ScheduleId":"`+scheduleID+`",`, "", 1),
		"disabled":         strings.ReplaceAll(valid, `"Enabled":true`, `"Enabled":false`),
		"greeting":         strings.ReplaceAll(valid, `"Greetings":[]`, `"Greetings":[{"ActiveType":"TextToSpeech","TextToSpeechPrompt":"foreign"}]`),
		"wrong-action":     strings.ReplaceAll(valid, "DisconnectCall", "TransferCallToTarget"),
		"resource-account": strings.ReplaceAll(valid, `"ApplicationInstances":[]`, `"ApplicationInstances":["`+attendantID+`"]`),
	} {
		t.Run(name, func(t *testing.T) {
			var value aa.AutoAttendant
			if json.Unmarshal([]byte(raw), &value) != nil {
				t.Fatal("authored flow response invalid")
			}
			gotSchedule, gotFlow, ok := importedFlow(&value, importFixture)
			if ok != (name == "valid") || (ok && (gotSchedule != scheduleID || gotFlow != flowID)) {
				t.Fatal("generated holiday flow qualification differs")
			}
		})
	}
}

func TestUnitHolidayImportRequiresExplicitPerRowSuccessAndSemanticCSV(t *testing.T) {
	t.Parallel()
	valid := `{"ImportHolidayStatusRecords":[{"Name":"` + importFixture + `","DataTimeRanges":[{"Start":"` + importStart + `","End":"` + importEnd + `"}],"Succeeded":true,"FailureReason":null}],"AutoAttendant":null}`
	for name, raw := range map[string]string{
		"success": valid, "day-first": strings.NewReplacer(importStart, "24/12/2028 09:00", importEnd, "27/12/2028 00:00").Replace(valid),
		"failed":          strings.ReplaceAll(valid, `"Succeeded":true`, `"Succeeded":false`),
		"missing-success": strings.ReplaceAll(valid, `"Succeeded":true,`, ""),
		"null-success":    strings.ReplaceAll(valid, `"Succeeded":true`, `"Succeeded":null`),
		"failure-reason":  strings.ReplaceAll(valid, `"FailureReason":null`, `"FailureReason":"skipped"`),
		"wrong-name":      strings.ReplaceAll(valid, importFixture, "foreign-fixed"),
		"wrong-range":     strings.ReplaceAll(valid, importStart, "2029-01-01T00:00:00"),
	} {
		t.Run(name, func(t *testing.T) {
			var result sched.HolidayImportResult
			if json.Unmarshal([]byte(raw), &result) != nil || importSucceeded(&result, importFixture) != (name == "success" || name == "day-first") {
				t.Fatal("import row outcome classified incorrectly")
			}
			if name == "success" {
				result.Statuses = append(result.Statuses, &sched.HolidayImportStatus{Succeeded: ptr(false)})
				if importSucceeded(&result, importFixture) {
					t.Fatal("partial multi-row success accepted")
				}
			}
		})
	}
	validCSV := string(holidayCSV(importFixture))
	for name, content := range map[string]string{"valid": validCSV, "bom": "\ufeff" + validCSV,
		"foreign-name":   strings.ReplaceAll(validCSV, importFixture, "foreign-fixed"),
		"wrong-range":    strings.ReplaceAll(validCSV, "24/12/2028", "25/12/2028"),
		"additional-row": validCSV + "foreign,24/12/2028 09:00,27/12/2028 00:00\r\n",
		"header-only":    "HolidayName,StartDateTime1,EndDateTime1\r\n",
		"ignored-header": strings.ReplaceAll(validCSV, "HolidayName", "Name"), "opaque": "\xff\x00"} {
		if exportedHolidayMatches([]byte(content), importFixture) != (name == "valid" || name == "bom" || name == "ignored-header") {
			t.Fatalf("semantic export classification differs: %s", name)
		}
	}
	if !errors.Is((holidayImportCleanup{}).Restore(t.Context(), lab.Entry{}), lab.ErrUnresolved) {
		t.Fatal("unsupported restore accepted")
	}
}

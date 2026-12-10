# PowerShell management API comparison

MicrosoftTeams **8.1.0**, SDK `ef905ff2332e204d8bde392ae3c71df5b9917f72`.

Static comparison of HTTP methods, route templates and query evidence. These are review candidates, not tenant-validation results or a parity percentage.

Module operations: 205; SDK operations resolved: 352; findings: 78.

| Classification | SDK service | Method | PowerShell route |
| --- | --- | --- | --- |
| query_delta_review | ai_agents | GET | `/Teams.PlatformService/AiAgents` |
| query_delta_review | ai_agents | GET | `/Teams.VoiceApps/aiagents` |
| missing_api_candidate | audio_prompts | DELETE | `/Teams.MediaStorage/audiofile/{id}/{id}` |
| query_delta_review | audio_prompts | GET | `/Teams.MediaStorage/audiofile/{id}/{id}` |
| query_delta_review | auto_attendants | GET | `/Teams.VoiceApps/auto-attendants` |
| query_delta_review | auto_attendants | GET | `/Teams.VoiceApps/auto-attendants/status/{id}` |
| missing_api_candidate | auto_attendants | GET | `/Teams.VoiceApps/auto-attendants/{id}/holidays` |
| missing_api_candidate | auto_attendants | PUT | `/Teams.VoiceApps/auto-attendants/{id}/holidays` |
| query_delta_review | call_queues | GET | `/Teams.VoiceApps/callqueues` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/auto-recording` |
| missing_api_candidate | call_templates | POST | `/Teams.VoiceApps/auto-recording` |
| missing_api_candidate | call_templates | DELETE | `/Teams.VoiceApps/auto-recording/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/auto-recording/{id}` |
| missing_api_candidate | call_templates | PUT | `/Teams.VoiceApps/auto-recording/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/compliance-recording` |
| missing_api_candidate | call_templates | POST | `/Teams.VoiceApps/compliance-recording` |
| missing_api_candidate | call_templates | DELETE | `/Teams.VoiceApps/compliance-recording/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/compliance-recording/{id}` |
| missing_api_candidate | call_templates | PUT | `/Teams.VoiceApps/compliance-recording/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/ivr-tags-template` |
| missing_api_candidate | call_templates | POST | `/Teams.VoiceApps/ivr-tags-template` |
| missing_api_candidate | call_templates | POST | `/Teams.VoiceApps/ivr-tags-template/ivr-tag/draft` |
| missing_api_candidate | call_templates | DELETE | `/Teams.VoiceApps/ivr-tags-template/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/ivr-tags-template/{id}` |
| missing_api_candidate | call_templates | PUT | `/Teams.VoiceApps/ivr-tags-template/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/shared-call-history-template` |
| missing_api_candidate | call_templates | POST | `/Teams.VoiceApps/shared-call-history-template` |
| missing_api_candidate | call_templates | DELETE | `/Teams.VoiceApps/shared-call-history-template/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/shared-call-history-template/{id}` |
| missing_api_candidate | call_templates | PUT | `/Teams.VoiceApps/shared-call-history-template/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/shared-voicemail-triage-settings` |
| missing_api_candidate | call_templates | POST | `/Teams.VoiceApps/shared-voicemail-triage-settings` |
| missing_api_candidate | call_templates | DELETE | `/Teams.VoiceApps/shared-voicemail-triage-settings/{id}` |
| missing_api_candidate | call_templates | GET | `/Teams.VoiceApps/shared-voicemail-triage-settings/{id}` |
| missing_api_candidate | call_templates | PUT | `/Teams.VoiceApps/shared-voicemail-triage-settings/{id}` |
| query_delta_review | configuration_diagnostics | GET | `/Skype.Policy/configurations/{id}` |
| query_delta_review | configuration_diagnostics | POST | `/Skype.Policy/configurations/{id}` |
| query_delta_review | configuration_diagnostics | GET | `/Skype.Policy/configurations/{id}/configuration/{id}` |
| missing_api_candidate | configuration_diagnostics | PATCH | `/Skype.Policy/configurations/{id}/configuration/{id}` |
| query_delta_review | configuration_diagnostics | PUT | `/Skype.Policy/configurations/{id}/configuration/{id}` |
| missing_api_candidate | configuration_diagnostics | POST | `/Skype.Policy/validate` |
| missing_api_candidate | configuration_diagnostics | POST | `/Skype.Policy/validate-batch` |
| query_delta_review | mainline_attendants | GET | `/Teams.VoiceApps/mainline-attendant-flow` |
| query_delta_review | mainline_attendants | GET | `/Teams.VoiceApps/mainline-attendant-flow/appointment-booking` |
| query_delta_review | mainline_attendants | GET | `/Teams.VoiceApps/mainline-attendant-flow/question-answer` |
| query_delta_review | mainline_attendants | GET | `/Teams.VoiceApps/mainline-attendant-flow/spam-detection-template` |
| query_delta_review | migration | GET | `/Teams.Mms/GetMeetingMigrationStatus` |
| query_delta_review | migration | GET | `/Teams.Mms/GetMeetingMigrationStatusSummary` |
| query_delta_review | migration | GET | `/Teams.Mms/GetMeetingMigrationTransactionHistory` |
| missing_api_candidate | migration | GET | `/Teams.Tenant/TenantMigrationDetail/{id}` |
| missing_api_candidate | policy_assignments | POST | `/Skype.Policy/groupPolicyAssignments/{id}/policyTypes/{id}` |
| missing_api_candidate | policy_assignments | PATCH | `/Skype.Policy/tenants/policies/{id}` |
| missing_api_candidate | policy_assignments | PATCH | `/Skype.Policy/users/{id}/policies/{id}` |
| missing_api_candidate | policy_assignments | POST | `/Teams.VerticalPackaging/package/operation/batchpackage` |
| query_delta_review | provisioning_diagnostics | GET | `/Teams.Cpc/bvdDiagnosticData/{id}/{id}/{id}` |
| missing_api_candidate | provisioning_diagnostics | POST | `/Teams.InternalSupport/SetBackfillToPubsub/{id}` |
| missing_api_candidate | provisioning_diagnostics | POST | `/Teams.Tenant/CustomHandlerCallback/{id}` |
| query_delta_review | provisioning_diagnostics | GET | `/Teams.Tenant/GetMASObjectChangelog` |
| missing_api_candidate | provisioning_diagnostics | GET | `/Teams.Tenant/GetSchemaDataFromMAS/{id}` |
| missing_api_candidate | provisioning_diagnostics | POST | `/Teams.Tenant/MsodsSync/{id}` |
| missing_api_candidate | provisioning_diagnostics | GET | `/Teams.UserSettings/api/v1/tenant/{id}/user/{id}` |
| missing_api_candidate | resource_accounts | GET | `/Teams.PlatformService/v2/ApplicationInstances` |
| missing_api_candidate | resource_accounts | GET | `/Teams.PlatformService/v2/ApplicationInstances/{id}` |
| missing_api_candidate | resource_accounts | GET | `/Teams.PlatformService/v2/ApplicationInstances/{id}/diagnostic` |
| missing_api_candidate | resource_accounts | POST | `/Teams.PlatformService/v2/ApplicationInstances/{id}/sync` |
| query_delta_review | resource_accounts | GET | `/Teams.PlatformService/v2/Legacy/ApplicationInstances` |
| query_delta_review | resource_accounts | GET | `/Teams.VoiceApps/applicationinstances` |
| query_delta_review | schedules | GET | `/Teams.VoiceApps/schedules` |
| missing_api_candidate | shifts_connections | DELETE | `/Teams.ShiftsConnector/api/v1/reports/errors` |
| missing_api_candidate | shifts_connections | DELETE | `/Teams.ShiftsConnector/api/v1/reports/errors/{id}` |
| query_delta_review | shifts_connections | GET | `/Teams.ShiftsConnector/api/v2/reports/errors` |
| missing_api_candidate | team_template | GET | `/Teams.Templates/api/TeamTemplates/v1.0/{id}` |
| missing_api_candidate | tenant_identity | GET | `/Teams.InternalSupport/GetAADTenantData/{id}` |
| missing_api_candidate | tenant_identity | GET | `/Teams.InternalSupport/GetAADUserData/{id}` |
| missing_api_candidate | tenant_identity | GET | `/Teams.Tenant/AadTenant/{id}` |
| query_delta_review | tenant_identity | GET | `/Teams.Tenant/tenants` |
| missing_api_candidate | tenant_identity | GET | `/Teams.Tenant/tenantsApp` |
| query_delta_review | tenant_identity | GET | `/Teams.VoiceApps/groups` |

## Extraction limits

- JSON retains the assembly/method and Go file/line evidence for each candidate.
- SDK working tree modified: false; the source SHA-256 identifies the actual audited files.
- Shared helpers and dynamic routes can remain unresolved. An unmatched operation is a candidate, not proof that no equivalent exists.
- Payload expressions and statically resolved query keys are retained in the SDK inventory. This tool does not prove omitted/null/false semantics or full payload equivalence.
- Module IL paths using other request-building patterns and delegated/sovereign branches require manual review. There is no full-coverage claim.
- Voice administration and PowerShell connection telemetry are listed separately in JSON.
- Downloaded module code is inspected as metadata and never imported or executed.

Unresolved SDK entry points: 512. Unresolved module methods: 29.

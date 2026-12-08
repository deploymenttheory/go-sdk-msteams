# Manual API examples

Each example loads credentials, constructs the SDK client, calls one service
method and prints the result, following the [Jamf Pro SDK examples](https://github.com/deploymenttheory/go-sdk-jamfpro-v2/tree/main/examples).

```text
examples/<api-name>/<service-name>/<Call>/main.go
examples/graph_api/channel/GetById/main.go
examples/teams_admin_api/teams_messaging_policy/List/main.go
```

## Configure and run

Fill in `examples/config.local.json`, which is gitignored. If it is missing, copy
`examples/config.example.json` there first. The required credential fields are:

```json
{
  "auth_method": "client-secret",
  "tenant_id": "your-tenant-id",
  "client_id": "your-client-id",
  "client_secret": "your-client-secret",
  "cloud": "commercial"
}
```

Keep real credentials out of the tracked template. Edit resource identifiers and
typed request values directly in the example you want to run, then run it from
the repository root:

```powershell
go run ./examples/teams_admin_api/teams_messaging_policy/List
go run ./examples/graph_api/channel/GetById
```

The SDK helper `msteams.LoadAuthConfigFromFile("examples/config.local.json")`
reads and locally validates client-secret credentials without authenticating or
reading environment variables. `msteams.NewClient(authConfig)` constructs the
client; the service call acquires its backend token. Change the path in the
example if running from another working directory.

| API | Service | Calls |
| --- | --- | ---: |
| Graph | [app_catalog](graph_api/app_catalog/README.md) | 8 |
| Graph | [app_installation](graph_api/app_installation/README.md) | 9 |
| Graph | [associated_team](graph_api/associated_team/README.md) | 6 |
| Graph | [change_notification_license_report](graph_api/change_notification_license_report/README.md) | 7 |
| Graph | [channel](graph_api/channel/README.md) | 9 |
| Graph | [channel_member](graph_api/channel_member/README.md) | 10 |
| Graph | [channel_user_management](graph_api/channel_user_management/README.md) | 3 |
| Graph | [directory_user](graph_api/directory_user/README.md) | 7 |
| Graph | [group](graph_api/group/README.md) | 7 |
| Graph | [group_member](graph_api/group_member/README.md) | 5 |
| Graph | [group_owner](graph_api/group_owner/README.md) | 5 |
| Graph | [shared_channel](graph_api/shared_channel/README.md) | 8 |
| Graph | [shared_channel_management](graph_api/shared_channel_management/README.md) | 4 |
| Graph | [team](graph_api/team/README.md) | 15 |
| Graph | [team_management](graph_api/team_management/README.md) | 6 |
| Graph | [team_member](graph_api/team_member/README.md) | 9 |
| Graph | [team_operation](graph_api/team_operation/README.md) | 1 |
| Graph | [team_user_management](graph_api/team_user_management/README.md) | 3 |
| Graph | [teams_artifact](graph_api/teams_artifact/README.md) | 4 |
| Teams Admin | [acs_federation_configuration](teams_admin_api/acs_federation_configuration/README.md) | 4 |
| Teams Admin | [ai_agents](teams_admin_api/ai_agents/README.md) | 8 |
| Teams Admin | [application_access_policy](teams_admin_api/application_access_policy/README.md) | 9 |
| Teams Admin | [application_meeting_configuration](teams_admin_api/application_meeting_configuration/README.md) | 4 |
| Teams Admin | [assignment_migration](teams_admin_api/assignment_migration/README.md) | 7 |
| Teams Admin | [audio_conferencing_prompts](teams_admin_api/audio_conferencing_prompts/README.md) | 4 |
| Teams Admin | [audio_prompts](teams_admin_api/audio_prompts/README.md) | 5 |
| Teams Admin | [auto_attendants](teams_admin_api/auto_attendants/README.md) | 20 |
| Teams Admin | [auto_recording_template](teams_admin_api/auto_recording_template/README.md) | 5 |
| Teams Admin | [batch_deployment](teams_admin_api/batch_deployment/README.md) | 2 |
| Teams Admin | [call_queues](teams_admin_api/call_queues/README.md) | 6 |
| Teams Admin | [cloud_call_data](teams_admin_api/cloud_call_data/README.md) | 2 |
| Teams Admin | [compliance_recording](teams_admin_api/compliance_recording/README.md) | 16 |
| Teams Admin | [compliance_recording_for_call_queue_template](teams_admin_api/compliance_recording_for_call_queue_template/README.md) | 5 |
| Teams Admin | [configuration_diagnostics](teams_admin_api/configuration_diagnostics/README.md) | 7 |
| Teams Admin | [conversation_role](teams_admin_api/conversation_role/README.md) | 6 |
| Teams Admin | [conversation_roles_setting](teams_admin_api/conversation_roles_setting/README.md) | 4 |
| Teams Admin | [custom_app_settings](teams_admin_api/custom_app_settings/README.md) | 4 |
| Teams Admin | [external_access_policy](teams_admin_api/external_access_policy/README.md) | 10 |
| Teams Admin | [mainline_attendants](teams_admin_api/mainline_attendants/README.md) | 18 |
| Teams Admin | [meeting_branding](teams_admin_api/meeting_branding/README.md) | 10 |
| Teams Admin | [migration](teams_admin_api/migration/README.md) | 8 |
| Teams Admin | [online_voicemail_policy](teams_admin_api/online_voicemail_policy/README.md) | 11 |
| Teams Admin | [online_voicemail_validation_configuration](teams_admin_api/online_voicemail_validation_configuration/README.md) | 4 |
| Teams Admin | [policy_assignments](teams_admin_api/policy_assignments/README.md) | 27 |
| Teams Admin | [policy_packages](teams_admin_api/policy_packages/README.md) | 10 |
| Teams Admin | [privacy_configuration](teams_admin_api/privacy_configuration/README.md) | 4 |
| Teams Admin | [private_channel_migration](teams_admin_api/private_channel_migration/README.md) | 1 |
| Teams Admin | [provisioning_diagnostics](teams_admin_api/provisioning_diagnostics/README.md) | 21 |
| Teams Admin | [recording_messages](teams_admin_api/recording_messages/README.md) | 6 |
| Teams Admin | [region](teams_admin_api/region/README.md) | 2 |
| Teams Admin | [resource_accounts](teams_admin_api/resource_accounts/README.md) | 11 |
| Teams Admin | [schedules](teams_admin_api/schedules/README.md) | 10 |
| Teams Admin | [shared_call_history_template](teams_admin_api/shared_call_history_template/README.md) | 5 |
| Teams Admin | [shared_voicemail_triage_settings_template](teams_admin_api/shared_voicemail_triage_settings_template/README.md) | 5 |
| Teams Admin | [shifts_connections](teams_admin_api/shifts_connections/README.md) | 25 |
| Teams Admin | [sip_devices_gateway](teams_admin_api/sip_devices_gateway/README.md) | 5 |
| Teams Admin | [tags_template](teams_admin_api/tags_template/README.md) | 5 |
| Teams Admin | [targeting_hierarchy](teams_admin_api/targeting_hierarchy/README.md) | 3 |
| Teams Admin | [targeting_hierarchy_v1](teams_admin_api/targeting_hierarchy_v1/README.md) | 3 |
| Teams Admin | [targeting_hierarchy_v2](teams_admin_api/targeting_hierarchy_v2/README.md) | 5 |
| Teams Admin | [targeting_policy](teams_admin_api/targeting_policy/README.md) | 5 |
| Teams Admin | [team_template](teams_admin_api/team_template/README.md) | 5 |
| Teams Admin | [teams_ai_policy](teams_admin_api/teams_ai_policy/README.md) | 10 |
| Teams Admin | [teams_app_permission_policy](teams_admin_api/teams_app_permission_policy/README.md) | 10 |
| Teams Admin | [teams_app_policy_configuration](teams_admin_api/teams_app_policy_configuration/README.md) | 4 |
| Teams Admin | [teams_app_setup_policy](teams_admin_api/teams_app_setup_policy/README.md) | 10 |
| Teams Admin | [teams_audio_conferencing_policy](teams_admin_api/teams_audio_conferencing_policy/README.md) | 10 |
| Teams Admin | [teams_byod_and_desks_policy](teams_admin_api/teams_byod_and_desks_policy/README.md) | 10 |
| Teams Admin | [teams_call_hold_policy](teams_admin_api/teams_call_hold_policy/README.md) | 10 |
| Teams Admin | [teams_call_park_policy](teams_admin_api/teams_call_park_policy/README.md) | 10 |
| Teams Admin | [teams_calling_policy](teams_admin_api/teams_calling_policy/README.md) | 10 |
| Teams Admin | [teams_channels_policy](teams_admin_api/teams_channels_policy/README.md) | 10 |
| Teams Admin | [teams_client_configuration](teams_admin_api/teams_client_configuration/README.md) | 4 |
| Teams Admin | [teams_cortana_policy](teams_admin_api/teams_cortana_policy/README.md) | 10 |
| Teams Admin | [teams_custom_banner_text](teams_admin_api/teams_custom_banner_text/README.md) | 6 |
| Teams Admin | [teams_education_assignments_app_policy](teams_admin_api/teams_education_assignments_app_policy/README.md) | 4 |
| Teams Admin | [teams_education_configuration](teams_admin_api/teams_education_configuration/README.md) | 4 |
| Teams Admin | [teams_enhanced_encryption_policy](teams_admin_api/teams_enhanced_encryption_policy/README.md) | 10 |
| Teams Admin | [teams_events_policy](teams_admin_api/teams_events_policy/README.md) | 10 |
| Teams Admin | [teams_external_access_configuration](teams_admin_api/teams_external_access_configuration/README.md) | 4 |
| Teams Admin | [teams_feedback_policy](teams_admin_api/teams_feedback_policy/README.md) | 10 |
| Teams Admin | [teams_files_policy](teams_admin_api/teams_files_policy/README.md) | 10 |
| Teams Admin | [teams_first_party_meeting_template_configuration](teams_admin_api/teams_first_party_meeting_template_configuration/README.md) | 4 |
| Teams Admin | [teams_guest_calling_configuration](teams_admin_api/teams_guest_calling_configuration/README.md) | 4 |
| Teams Admin | [teams_guest_meeting_configuration](teams_admin_api/teams_guest_meeting_configuration/README.md) | 4 |
| Teams Admin | [teams_guest_messaging_configuration](teams_admin_api/teams_guest_messaging_configuration/README.md) | 4 |
| Teams Admin | [teams_ip_phone_policy](teams_admin_api/teams_ip_phone_policy/README.md) | 10 |
| Teams Admin | [teams_media_connectivity_policy](teams_admin_api/teams_media_connectivity_policy/README.md) | 10 |
| Teams Admin | [teams_media_logging_policy](teams_admin_api/teams_media_logging_policy/README.md) | 7 |
| Teams Admin | [teams_meeting_broadcast_configuration](teams_admin_api/teams_meeting_broadcast_configuration/README.md) | 4 |
| Teams Admin | [teams_meeting_broadcast_policy](teams_admin_api/teams_meeting_broadcast_policy/README.md) | 10 |
| Teams Admin | [teams_meeting_configuration](teams_admin_api/teams_meeting_configuration/README.md) | 4 |
| Teams Admin | [teams_meeting_policy](teams_admin_api/teams_meeting_policy/README.md) | 10 |
| Teams Admin | [teams_meeting_template_configuration](teams_admin_api/teams_meeting_template_configuration/README.md) | 3 |
| Teams Admin | [teams_meeting_template_permission_policy](teams_admin_api/teams_meeting_template_permission_policy/README.md) | 10 |
| Teams Admin | [teams_messaging_configuration](teams_admin_api/teams_messaging_configuration/README.md) | 4 |
| Teams Admin | [teams_messaging_policy](teams_admin_api/teams_messaging_policy/README.md) | 10 |
| Teams Admin | [teams_migration_configuration](teams_admin_api/teams_migration_configuration/README.md) | 4 |
| Teams Admin | [teams_mobility_policy](teams_admin_api/teams_mobility_policy/README.md) | 10 |
| Teams Admin | [teams_multi_tenant_organization_configuration](teams_admin_api/teams_multi_tenant_organization_configuration/README.md) | 4 |
| Teams Admin | [teams_network_roaming_policy](teams_admin_api/teams_network_roaming_policy/README.md) | 6 |
| Teams Admin | [teams_notification_and_feeds_policy](teams_admin_api/teams_notification_and_feeds_policy/README.md) | 6 |
| Teams Admin | [teams_personal_attendant_policy](teams_admin_api/teams_personal_attendant_policy/README.md) | 10 |
| Teams Admin | [teams_recording_roll_out_policy](teams_admin_api/teams_recording_roll_out_policy/README.md) | 10 |
| Teams Admin | [teams_remote_log_collection_configuration](teams_admin_api/teams_remote_log_collection_configuration/README.md) | 3 |
| Teams Admin | [teams_remote_log_collection_device](teams_admin_api/teams_remote_log_collection_device/README.md) | 6 |
| Teams Admin | [teams_room_video_tele_conferencing_policy](teams_admin_api/teams_room_video_tele_conferencing_policy/README.md) | 10 |
| Teams Admin | [teams_shared_calling_routing_policy](teams_admin_api/teams_shared_calling_routing_policy/README.md) | 10 |
| Teams Admin | [teams_shifts_app_policy](teams_admin_api/teams_shifts_app_policy/README.md) | 4 |
| Teams Admin | [teams_shifts_policy](teams_admin_api/teams_shifts_policy/README.md) | 10 |
| Teams Admin | [teams_sip_devices_configuration](teams_admin_api/teams_sip_devices_configuration/README.md) | 4 |
| Teams Admin | [teams_template_permission_policy](teams_admin_api/teams_template_permission_policy/README.md) | 6 |
| Teams Admin | [teams_tenant_abuse_configuration](teams_admin_api/teams_tenant_abuse_configuration/README.md) | 4 |
| Teams Admin | [teams_update_management_policy](teams_admin_api/teams_update_management_policy/README.md) | 10 |
| Teams Admin | [teams_upgrade_configuration](teams_admin_api/teams_upgrade_configuration/README.md) | 4 |
| Teams Admin | [teams_upgrade_policy](teams_admin_api/teams_upgrade_policy/README.md) | 7 |
| Teams Admin | [teams_vdi_policy](teams_admin_api/teams_vdi_policy/README.md) | 10 |
| Teams Admin | [teams_virtual_appointments_policy](teams_admin_api/teams_virtual_appointments_policy/README.md) | 10 |
| Teams Admin | [teams_voice_applications_policy](teams_admin_api/teams_voice_applications_policy/README.md) | 10 |
| Teams Admin | [teams_work_load_policy](teams_admin_api/teams_work_load_policy/README.md) | 10 |
| Teams Admin | [teams_work_location_detection_policy](teams_admin_api/teams_work_location_detection_policy/README.md) | 10 |
| Teams Admin | [tenant_configuration](teams_admin_api/tenant_configuration/README.md) | 4 |
| Teams Admin | [tenant_federation_configuration](teams_admin_api/tenant_federation_configuration/README.md) | 4 |
| Teams Admin | [tenant_identity](teams_admin_api/tenant_identity/README.md) | 14 |
| Teams Admin | [tenant_migration_configuration](teams_admin_api/tenant_migration_configuration/README.md) | 4 |
| Teams Admin | [unified_apps](teams_admin_api/unified_apps/README.md) | 9 |

All 940 public service operations and pagers across 119
SDK packages have examples in 126 service folders. Separate template,
group-owner/member and hierarchy-version collections each have their own folder.
CRUD methods use `Create`, `GetById`, `UpdateById` and `DeleteById` where supported.
Local model builders and service constructors are covered in package examples/tests.

Shifts connection creation and validation also read the optional
`shifts_connector_settings` object from the same local file. Populate it with the
keys required by your connector, such as `apiUrl`, `appKey`, `clientId` or
`clientSecret`. Keep those values in the ignored file. These examples print only
resource identifiers or HTTP status; cloud-call data examples print counts.

Each command has a 90-second context and returns a nonzero exit status on error.
Paging examples cap traversal at 10 pages / 1,000 items and retain partial results
on failure. Shared-channel creation reports a receipt; use the team_operation
GetById example to read its status explicitly. Group assignment acceptance is separate from
completed propagation. Results may contain private tenant data; keep output local.

Native updates send one PATCH or PUT according to the endpoint. PATCH examples
show sparse fields; PUT examples supply the replacement resource. Empty responses
print null or an HTTP status; use GetById explicitly for a subsequent read. Full
list fields replace the supplied list. Explicit management workflows remain
available in their own service folders and document the calls they combine.

Some operations need an authentication mode or privileges beyond the shared
client-secret setup. AI knowledge calls require delegated credentials; certain
tenant identity reads are support-only, and GetOnlineDirectoryTenant always
returns its documented deprecation error without a remote call. Each service's
instructions identify these restrictions rather than hiding or bypassing them.

Mutations run immediately when invoked. Use dedicated fixtures, record original
values, read back changes and restore or delete only what you changed. The service
READMEs describe those steps. No acceptance workflow or automatic cleanup runs.
Permissions, consent and licensing are tenant requirements; successful credential
loading or compilation does not establish that an API call will succeed.

```powershell
go build -p 2 ./examples/...
go vet -p 2 ./examples/...
```

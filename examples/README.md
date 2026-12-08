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
`examples/config.example.json` there first. The credential file contains only:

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
| Graph | [channel](graph_api/channel/README.md) | 9 |
| Graph | [team_member](graph_api/team_member/README.md) | 9 |
| Graph | [group](graph_api/group/README.md) | 7 |
| Graph | [team](graph_api/team/README.md) | 15 |
| Graph | [team_operation](graph_api/team_operation/README.md) | 1 |
| Teams Admin | [ai_agents](teams_admin_api/ai_agents/README.md) | 8 |
| Teams Admin | [tenant_identity](teams_admin_api/tenant_identity/README.md) | 14 |
| Teams Admin | [teams_messaging_policy](teams_admin_api/teams_messaging_policy/README.md) | 10 |
| Teams Admin | [teams_meeting_policy](teams_admin_api/teams_meeting_policy/README.md) | 10 |
| Teams Admin | [teams_client_configuration](teams_admin_api/teams_client_configuration/README.md) | 4 |
| Teams Admin | [teams_guest_messaging_configuration](teams_admin_api/teams_guest_messaging_configuration/README.md) | 5 |
| Teams Admin | [teams_guest_meeting_configuration](teams_admin_api/teams_guest_meeting_configuration/README.md) | 4 |
| Teams Admin | [teams_meeting_configuration](teams_admin_api/teams_meeting_configuration/README.md) | 4 |
| Teams Admin | [teams_byod_and_desks_policy](teams_admin_api/teams_byod_and_desks_policy/README.md) | 10 |
| Teams Admin | [teams_app_permission_policy](teams_admin_api/teams_app_permission_policy/README.md) | 10 |
| Teams Admin | [teams_app_setup_policy](teams_admin_api/teams_app_setup_policy/README.md) | 10 |
| Teams Admin | [teams_app_policy_configuration](teams_admin_api/teams_app_policy_configuration/README.md) | 4 |
| Teams Admin | [teams_calling_policy](teams_admin_api/teams_calling_policy/README.md) | 10 |
| Teams Admin | [teams_call_hold_policy](teams_admin_api/teams_call_hold_policy/README.md) | 10 |
| Teams Admin | [teams_channels_policy](teams_admin_api/teams_channels_policy/README.md) | 10 |
| Teams Admin | [teams_files_policy](teams_admin_api/teams_files_policy/README.md) | 10 |
| Teams Admin | [teams_feedback_policy](teams_admin_api/teams_feedback_policy/README.md) | 10 |
| Teams Admin | [teams_recording_roll_out_policy](teams_admin_api/teams_recording_roll_out_policy/README.md) | 10 |
| Teams Admin | [teams_notification_and_feeds_policy](teams_admin_api/teams_notification_and_feeds_policy/README.md) | 6 |

All 200 public service methods in these twenty-four packages have an example.
Refactored methods and their folders use `Create`, `GetById`, `UpdateById` and
`DeleteById` where supported. Model helpers and service constructors are outside
this batch.

Each command has a 90-second context and returns a nonzero exit status on error.
Paging examples cap traversal at 10 pages / 1,000 items and retain partial results
on failure. Shared-channel creation reports a receipt; use the team_operation
GetById example to read its status explicitly. Group assignment acceptance is separate from
completed propagation. Results may contain private tenant data; keep output local.

The refactored Teams Admin updates send one sparse PATCH. Empty responses print
null; use GetById explicitly to read the resulting resource. App-policy list
fields replace the entire supplied list, while omitted fields remain untouched.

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
go build ./examples/...
go vet ./examples/...
```

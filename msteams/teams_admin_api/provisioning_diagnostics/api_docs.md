# provisioning diagnostics

Use `sdk.TeamsAdminAPI.ProvisioningDiagnostics`.

| Method | Result |
| --- | --- |
| `ValidateUserMove` | `*DeploymentInfo, *resty.Response, error` |
| `BeginUserMove` | `*MigrationData, *resty.Response, error` |
| `CompleteUserMove` | `*resty.Response, error` |
| `GetUserMovePolicies` | `[]*KeyValue, *resty.Response, error` |
| `RollbackUserMove` | `*resty.Response, error` |
| `RehomeUserMove` | `*resty.Response, error` |
| `SetMovedResourceData` | `*resty.Response, error` |
| `GetUserProvisioningHistory` | `*UserHistory, *resty.Response, error` |
| `InvokeNgtProvHandler` | `*resty.Response, error` |
| `SyncDirectoryObject` | `*resty.Response, error` |
| `GetDirectoryDiagnosticData` | `[]*DirectoryDiagnosticEntity, *resty.Response, error` |
| `ListObjectChangelog` | `[]*ChangelogItem, *resty.Response, error` |
| `ListVersionedSchemaData` | `[]map[string]json.RawMessage, *resty.Response, error` |
| `GetUserSetting` | `string, *resty.Response, error` |
| `SetUserSetting` | `string, *resty.Response, error` |
| `InvokeCustomHandlerCallback` | `map[string]json.RawMessage, *resty.Response, error` |
| `InvokeCustomHandler` | `*CustomHandlerResult, *resty.Response, error` |
| `SyncDirectObjects` | `*resty.Response, error` |
| `SyncMsodsObjects` | `*resty.Response, error` |
| `RehomeUser` | `*resty.Response, error` |
| `SetTenantUserBackfill` | `*OperationResult, *resty.Response, error` |

These are native support operations for provisioning, directory synchronization, hosted migration and user settings. BeginUserMove/CompleteUserMove and other actions send one endpoint request each; the caller sequences them. Read-like POST operations retain their established safe-replay classification, while mutations are not automatically replayed. Requests retain typed GUID/region/deployment validation. Internal support entitlement is separate from ordinary tenant administrator access.

Methods retain the HTTP response when the server rejects a request or its body cannot be decoded. Resource-returning mutations expose the actual server body, with nil for an empty acknowledgement. A successful HTTP response does not establish downstream propagation.

Requests retain the existing ConfigAPI routing and lazy authentication/discovery. Discovery selects the endpoint and does not load the resource being changed.

See [manual examples](../../../examples/teams_admin_api/provisioning_diagnostics/README.md) and the package tests. Examples load the existing ignored `examples/config.local.json` through `msteams.LoadAuthConfigFromFile`.

The refactored sequence is verified offline. Historical response fixtures remain evidence of their recorded tenant runs; this refactor does not claim a new live qualification.

# provisioning_diagnostics

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed inputs in each example before running it.
Each example invokes one SDK method and prints its resource or HTTP status.

- [ValidateUserMove](ValidateUserMove/main.go)
- [BeginUserMove](BeginUserMove/main.go)
- [CompleteUserMove](CompleteUserMove/main.go)
- [GetUserMovePolicies](GetUserMovePolicies/main.go)
- [RollbackUserMove](RollbackUserMove/main.go)
- [RehomeUserMove](RehomeUserMove/main.go)
- [SetMovedResourceData](SetMovedResourceData/main.go)
- [GetUserProvisioningHistory](GetUserProvisioningHistory/main.go)
- [InvokeNgtProvHandler](InvokeNgtProvHandler/main.go)
- [SyncDirectoryObject](SyncDirectoryObject/main.go)
- [GetDirectoryDiagnosticData](GetDirectoryDiagnosticData/main.go)
- [ListObjectChangelog](ListObjectChangelog/main.go)
- [ListVersionedSchemaData](ListVersionedSchemaData/main.go)
- [GetUserSetting](GetUserSetting/main.go)
- [SetUserSetting](SetUserSetting/main.go)
- [InvokeCustomHandlerCallback](InvokeCustomHandlerCallback/main.go)
- [InvokeCustomHandler](InvokeCustomHandler/main.go)
- [SyncDirectObjects](SyncDirectObjects/main.go)
- [SyncMsodsObjects](SyncMsodsObjects/main.go)
- [RehomeUser](RehomeUser/main.go)
- [SetTenantUserBackfill](SetTenantUserBackfill/main.go)

See [service documentation](../../../msteams/teams_admin_api/provisioning_diagnostics/api_docs.md).
Updates send caller-selected settings directly. Where a list is selected, supply
the complete replacement list. Read, verify and restore settings explicitly.

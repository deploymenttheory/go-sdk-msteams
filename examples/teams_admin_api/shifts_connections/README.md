# Shifts Connections examples

Run one method from the repository root with `go run ./examples/teams_admin_api/shifts_connections/<Method>`. Authentication comes from the ignored `examples/config.local.json`. Replace the IDs and values in the selected file with your test resources. Each example calls one remote SDK method.

Full replacement updates send the settings shown in the example; include every existing setting you intend to keep.

Set the connector-specific `shifts_connector_settings` object in `examples/config.local.json` for CreateConnection, ReplaceConnectionById and Validate. Its keys depend on the selected connector; credentials remain in this ignored file. Connection examples print IDs and HTTP status only.

- [ListConnectors](ListConnectors/main.go)
- [ListInstances](ListInstances/main.go)
- [ListConnections](ListConnections/main.go)
- [GetConnectionById](GetConnectionById/main.go)
- [DeleteConnectionById](DeleteConnectionById/main.go)
- [GetInstanceById](GetInstanceById/main.go)
- [DeleteInstanceById](DeleteInstanceById/main.go)
- [CreateConnection](CreateConnection/main.go)
- [Validate](Validate/main.go)
- [UpdateConnectionById](UpdateConnectionById/main.go)
- [ReplaceConnectionById](ReplaceConnectionById/main.go)
- [CreateInstance](CreateInstance/main.go)
- [ReplaceInstanceById](ReplaceInstanceById/main.go)
- [UpdateInstanceById](UpdateInstanceById/main.go)
- [ListErrorReports](ListErrorReports/main.go)
- [GetErrorReportById](GetErrorReportById/main.go)
- [GetOperationById](GetOperationById/main.go)
- [GetSyncResult](GetSyncResult/main.go)
- [ListTeamMaps](ListTeamMaps/main.go)
- [ListInstanceWfmTeams](ListInstanceWfmTeams/main.go)
- [ListConnectionWfmTeams](ListConnectionWfmTeams/main.go)
- [ListWfmUsers](ListWfmUsers/main.go)
- [MapTeams](MapTeams/main.go)
- [DeleteTeamMap](DeleteTeamMap/main.go)
- [ClearSchedule](ClearSchedule/main.go)

# team_operation

Run from the repository root after setting up [credentials](../../README.md).
Edit the team and operation IDs in [GetById](GetById/main.go), then run:

```powershell
go run ./examples/graph_api/team_operation/GetById
```

This reads the actual beta operation resource once. Use IDs from a shared-channel
creation receipt and leave more than 30 seconds between checks. Status and error
details are server data; the example does not wait or submit a mutation.

Native team creation/archive receipts use
[team/GetOperationById](../team/GetOperationById/main.go) on v1.0 instead.
See the [API documentation](../../../msteams/graph_api/team_operation/api_docs.md).

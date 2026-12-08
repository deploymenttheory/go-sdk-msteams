# TeamsCallHoldPolicies examples

Run from the repository root. Put credentials in the gitignored `examples/config.local.json` described in [the examples guide](../../README.md), then replace the example IDs and settings.

```powershell
go run ./examples/teams_admin_api/teams_call_hold_policy/GetById
```

| Method | Effect |
| --- | --- |
| [GetById](GetById/main.go) | Reads policies. |
| [List](List/main.go) | Reads policies. |
| [ListFiltered](ListFiltered/main.go) | Reads policies. |
| [Create](Create/main.go) | Creates an unassigned test policy. |
| [UpdateById](UpdateById/main.go) | Sends only the supplied settings in one PATCH. |
| [DeleteById](DeleteById/main.go) | Deletes the example policy; remove its assignments first. |
| [AssignToUser](AssignToUser/main.go) | Assigns a policy; retain the original assignment for restoration. |
| [AssignToGroup](AssignToGroup/main.go) | Assigns a policy; retain the original assignment for restoration. |
| [AssignTenantDefault](AssignTenantDefault/main.go) | Changes the tenant default; record its current policy for restoration. |
| [Assign](Assign/main.go) | Assigns a policy; retain the original assignment for restoration. |

Each example makes one service call and prints the returned resource or HTTP status as JSON. A successful write can return no resource body; use `GetById` separately to inspect the stored policy.

For creation, supply the ID of an audio file already uploaded to the tenant.

See [API details](../../../msteams/teams_admin_api/teams_call_hold_policy/api_docs.md) for authorization and assignment semantics.

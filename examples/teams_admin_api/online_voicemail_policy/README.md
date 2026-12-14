# OnlineVoicemailPolicies examples

Run from the repository root using the gitignored `examples/config.local.json` in [the examples guide](../../README.md). Replace the IDs and setting values before running a write example.

```powershell
go run ./examples/teams_admin_api/online_voicemail_policy/GetById
```

| Method | Effect |
| --- | --- |
| [Assign](Assign/main.go) | Changes an assignment; record the original policy for restoration. |
| [AssignUser](AssignUser/main.go) | Changes an assignment; record the original policy for restoration. |
| [AssignTenantDefault](AssignTenantDefault/main.go) | Changes an assignment; record the original policy for restoration. |
| [AssignGroup](AssignGroup/main.go) | Changes an assignment; record the original policy for restoration. |
| [Create](Create/main.go) | Creates an unassigned test policy. |
| [DeleteById](DeleteById/main.go) | Deletes the policy; remove its assignments first. |
| [GetAssignmentOperation](GetAssignmentOperation/main.go) | Reads policy data. |
| [GetById](GetById/main.go) | Reads policy data. |
| [List](List/main.go) | Reads policy data. |
| [ListFiltered](ListFiltered/main.go) | Reads policy data. |
| [UpdateById](UpdateById/main.go) | Submits the supplied settings directly; read back separately if needed. |

Every example makes one service call. Create reads the saved resource after an empty 201. A successful update may return no body. `GetById` reads an existing resource; assignment submission does not establish propagation.

See [API details](../../../msteams/teams_admin_api/online_voicemail_policy/api_docs.md).

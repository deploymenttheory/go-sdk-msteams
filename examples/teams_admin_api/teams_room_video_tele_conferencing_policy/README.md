# TeamsRoomVideoTeleConferencingPolicies examples

Run from the repository root using the gitignored `examples/config.local.json` in [the examples guide](../../README.md). Replace the IDs and setting values before running a write example.

```powershell
go run ./examples/teams_admin_api/teams_room_video_tele_conferencing_policy/GetById
```

| Method | Effect |
| --- | --- |
| [AssignToUser](AssignToUser/main.go) | Changes an assignment; record the original policy for restoration. |
| [AssignTenantDefault](AssignTenantDefault/main.go) | Changes an assignment; record the original policy for restoration. |
| [AssignToGroup](AssignToGroup/main.go) | Changes an assignment; record the original policy for restoration. |
| [Assign](Assign/main.go) | Changes an assignment; record the original policy for restoration. |
| [GetById](GetById/main.go) | Reads policy data. |
| [List](List/main.go) | Reads policy data. |
| [ListFiltered](ListFiltered/main.go) | Reads policy data. |
| [UpdateById](UpdateById/main.go) | Submits the supplied settings directly; read back separately if needed. |
| [DeleteById](DeleteById/main.go) | Deletes the policy; remove its assignments first. |
| [Create](Create/main.go) | Creates an unassigned test policy. |

Every example makes one service call. Create reads the saved resource after an empty 201. A successful update may return no body. `GetById` reads an existing resource; assignment submission does not establish propagation.

See [API details](../../../msteams/teams_admin_api/teams_room_video_tele_conferencing_policy/api_docs.md).

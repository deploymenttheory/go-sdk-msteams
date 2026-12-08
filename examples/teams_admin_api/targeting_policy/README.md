# TargetingPolicies examples

Run from the repository root using the gitignored `examples/config.local.json` in [the examples guide](../../README.md). Replace the IDs and setting values before running a write example.

```powershell
go run ./examples/teams_admin_api/targeting_policy/GetById
```

| Method | Effect |
| --- | --- |
| [ListFiltered](ListFiltered/main.go) | Reads policy data. |
| [GetById](GetById/main.go) | Reads policy data. |
| [List](List/main.go) | Reads policy data. |
| [UpdateById](UpdateById/main.go) | Submits the supplied settings directly; read back separately if needed. |
| [DeleteById](DeleteById/main.go) | Deletes the policy; remove its assignments first. |

Every example makes one service call. A successful write may return no body. `GetById` is an explicit, separate read; assignment submission does not establish propagation.

See [API details](../../../msteams/teams_admin_api/targeting_policy/api_docs.md).

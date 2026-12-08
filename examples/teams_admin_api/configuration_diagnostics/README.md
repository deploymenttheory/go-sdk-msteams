# configuration_diagnostics

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed inputs in each example before running it.
Each example invokes one SDK method and prints its resource or HTTP status.

- [List](List/main.go)
- [GetById](GetById/main.go)
- [Create](Create/main.go)
- [UpdateById](UpdateById/main.go)
- [DeleteById](DeleteById/main.go)
- [ClearCache](ClearCache/main.go)
- [PublishPolicySchemaDefaults](PublishPolicySchemaDefaults/main.go)

See [service documentation](../../../msteams/teams_admin_api/configuration_diagnostics/api_docs.md).
Updates send caller-selected settings directly. Where a list is selected, supply
the complete replacement list. Read, verify and restore settings explicitly.

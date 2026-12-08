# teams_app_permission_policy

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed request values directly in each `main.go`.
See the [service API documentation](../../../msteams/teams_admin_api/teams_app_permission_policy/api_docs.md)
for permissions, identity formats and server restrictions.

| Call | Effect |
| --- | --- |
| [GetById](GetById/main.go) | Reads the selected resource |
| [List](List/main.go) | Reads the collection |
| [ListFiltered](ListFiltered/main.go) | Reads and filters the collection |
| [UpdateById](UpdateById/main.go) | Sends one sparse PATCH |
| [Create](Create/main.go) | Creates an unassigned custom policy |
| [DeleteById](DeleteById/main.go) | Deletes the selected custom policy |
| [Assign](Assign/main.go) | Assigns to the explicit scope |
| [AssignUser](AssignUser/main.go) | Changes a user assignment |
| [AssignGroup](AssignGroup/main.go) | Changes a group assignment |
| [AssignTenantDefault](AssignTenantDefault/main.go) | Changes the tenant default |

Example: `go run ./examples/teams_admin_api/teams_app_permission_policy/GetById`

Updates send one sparse PATCH and print the server resource, or null for an empty response. Read and record original settings first, verify changes with GetById, and restore the changed fields explicitly. Omitted settings are preserved; false and null are explicit values.

Use a dedicated custom policy. Record and restore assignments before deleting it. AssignTenantDefault changes the tenant-wide default; submitted grants do not establish effective propagation. Delete only the policy created for this test.

A selected list is a full replacement. Omit it to preserve the current list; use `policy.Set([]*resource.CatalogApp{})` (permission policy) or the corresponding setup element type to clear it. Explicit null list values are rejected.

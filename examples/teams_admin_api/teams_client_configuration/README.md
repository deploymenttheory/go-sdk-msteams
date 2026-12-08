# teams_client_configuration

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed request values directly in each example's `main.go`.
See the [service API documentation](../../../msteams/teams_admin_api/teams_client_configuration/api_docs.md)
for permissions and server restrictions.

| Call | SDK method | Effect |
| --- | --- | --- |
| [GetById](GetById/main.go) | `GetById` | Read only |
| [List](List/main.go) | `List` | Read only |
| [ListFiltered](ListFiltered/main.go) | `ListFiltered` | Read only |
| [UpdateById](UpdateById/main.go) | `UpdateById` | Changes the selected resource |

Example: `go run ./examples/teams_admin_api/teams_client_configuration/List`

Read and record original settings before mutation. Requests show explicit typed fields; omission, false and null have distinct meanings. UpdateById sends one sparse PATCH and returns the server resource, or nil for an empty response. Read back with GetById and restore selected fields explicitly.

Client configuration can affect the whole tenant; restore the original values explicitly. No create/delete operations exist on this service.

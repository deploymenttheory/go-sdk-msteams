# teams_meeting_policy

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed request values directly in each example's `main.go`.
See the [service API documentation](../../../msteams/teams_admin_api/teams_meeting_policy/api_docs.md)
for permissions and server restrictions.

| Call | SDK method | Effect |
| --- | --- | --- |
| [Assign](Assign/main.go) | `Assign` | Changes policy assignments |
| [AssignTenantDefault](AssignTenantDefault/main.go) | `AssignTenantDefault` | Changes the tenant default |
| [AssignToGroup](AssignToGroup/main.go) | `AssignToGroup` | Changes policy assignments |
| [AssignToUser](AssignToUser/main.go) | `AssignToUser` | Changes policy assignments |
| [Create](Create/main.go) | `Create` | Creates a custom policy |
| [DeleteById](DeleteById/main.go) | `DeleteById` | Deletes the selected resource |
| [GetById](GetById/main.go) | `GetById` | Read only |
| [List](List/main.go) | `List` | Read only |
| [ListFiltered](ListFiltered/main.go) | `ListFiltered` | Read only |
| [UpdateById](UpdateById/main.go) | `UpdateById` | Changes the selected resource |

Example: `go run ./examples/teams_admin_api/teams_meeting_policy/List`

Read and record original settings before mutation. Requests show explicit typed fields; omission, false and null have distinct meanings. UpdateById sends one sparse PATCH and returns the server resource, or nil for an empty response. Read back with GetById and restore selected fields explicitly.

Use a uniquely named custom test policy, never delete Global, restore test assignments before deleting a policy, and verify cleanup. AssignTenantDefault changes the tenant-wide default. Group acceptance is not completed propagation; retain its operation ID and verify the effective assignment in Teams administration.

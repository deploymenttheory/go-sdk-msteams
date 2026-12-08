# Meeting Branding examples

Run these programs from the repository root after configuring the ignored `examples/config.local.json` auth file. Replace the placeholders in the selected program before running it. Each program makes one explicit service call and prints JSON.

| Method | Run |
| --- | --- |
| `List` | `go run ./examples/teams_admin_api/meeting_branding/List` |
| `ListFiltered` | `go run ./examples/teams_admin_api/meeting_branding/ListFiltered` |
| `GetById` | `go run ./examples/teams_admin_api/meeting_branding/GetById` |
| `Create` | `go run ./examples/teams_admin_api/meeting_branding/Create` |
| `UpdateById` | `go run ./examples/teams_admin_api/meeting_branding/UpdateById` |
| `DeleteById` | `go run ./examples/teams_admin_api/meeting_branding/DeleteById` |
| `Assign` | `go run ./examples/teams_admin_api/meeting_branding/Assign` |
| `AssignUser` | `go run ./examples/teams_admin_api/meeting_branding/AssignUser` |
| `AssignTenantDefault` | `go run ./examples/teams_admin_api/meeting_branding/AssignTenantDefault` |
| `AssignGroup` | `go run ./examples/teams_admin_api/meeting_branding/AssignGroup` |

Create and update return only the resource supplied by the server; an empty successful response prints `null`. Call a read example explicitly to inspect persisted state.

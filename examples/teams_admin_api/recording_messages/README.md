# Recording Messages examples

Run these programs from the repository root after configuring the ignored `examples/config.local.json` auth file. Replace the placeholders in the selected program before running it. Each program makes one explicit service call and prints JSON.

Supply the complete `Global/<id>` resource identifier. `Create` uses a caller-selected UUID.

| Method | Run |
| --- | --- |
| `List` | `go run ./examples/teams_admin_api/recording_messages/List` |
| `ListFiltered` | `go run ./examples/teams_admin_api/recording_messages/ListFiltered` |
| `GetById` | `go run ./examples/teams_admin_api/recording_messages/GetById` |
| `Create` | `go run ./examples/teams_admin_api/recording_messages/Create` |
| `UpdateById` | `go run ./examples/teams_admin_api/recording_messages/UpdateById` |
| `DeleteById` | `go run ./examples/teams_admin_api/recording_messages/DeleteById` |

Create and update return only the resource supplied by the server; an empty successful response prints `null`. Call a read example explicitly to inspect persisted state.

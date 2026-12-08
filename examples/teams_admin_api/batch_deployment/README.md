# Batch Deployment examples

Run these programs from the repository root after configuring the ignored `examples/config.local.json` auth file. Replace the placeholders in the selected program before running it. Each program makes one explicit service call and prints JSON.

`Create` reads your `examples/Teams.csv` and `examples/Users.csv` files into a deployment archive. `GetById` uses the returned `instanceId`.

| Method | Run |
| --- | --- |
| `Create` | `go run ./examples/teams_admin_api/batch_deployment/Create` |
| `GetById` | `go run ./examples/teams_admin_api/batch_deployment/GetById` |

Create prints the native submission receipt. Copy its instance ID into GetById to read the service status explicitly.


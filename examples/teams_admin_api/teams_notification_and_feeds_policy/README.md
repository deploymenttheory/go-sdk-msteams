# Teams notification and feeds policies

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed request values directly in each `main.go`.
See the [service API documentation](../../../msteams/teams_admin_api/teams_notification_and_feeds_policy/api_docs.md).

| Call | Effect |
| --- | --- |
| [GetById](GetById/main.go) | Reads the selected policy |
| [List](List/main.go) | Reads the collection |
| [ListFiltered](ListFiltered/main.go) | Reads and filters the collection |
| [Create](Create/main.go) | Creates an unassigned custom policy |
| [UpdateById](UpdateById/main.go) | Sends one sparse PATCH |
| [DeleteById](DeleteById/main.go) | Deletes the selected custom policy |

Example: `go run ./examples/teams_admin_api/teams_notification_and_feeds_policy/GetById`

Use a dedicated custom policy. Create, update and delete each send one request;
an empty response prints null. Read the resource with GetById to check persistence.
Omitted settings are preserved; null explicitly clears a nullable value.
Delete only the policy created for this test.

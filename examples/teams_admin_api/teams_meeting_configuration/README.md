# teams_meeting_configuration

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed request values directly in each `main.go`.
See the [service API documentation](../../../msteams/teams_admin_api/teams_meeting_configuration/api_docs.md)
for permissions, identity formats and server restrictions.

| Call | Effect |
| --- | --- |
| [GetById](GetById/main.go) | Reads the selected resource |
| [List](List/main.go) | Reads the collection |
| [ListFiltered](ListFiltered/main.go) | Reads and filters the collection |
| [UpdateById](UpdateById/main.go) | Sends one sparse PATCH |

Example: `go run ./examples/teams_admin_api/teams_meeting_configuration/GetById`

Updates send one sparse PATCH and print the server resource, or null for an empty response. Read and record original settings first, verify changes with GetById, and restore the changed fields explicitly. Omitted settings are preserved; false and null are explicit values.

The Global configuration affects the tenant. Record its original setting before running UpdateById and restore that setting after verification.

PublishedEntraAuthenticationContexts, when supplied, replaces the complete list. The example edits only footer text and leaves that list omitted.

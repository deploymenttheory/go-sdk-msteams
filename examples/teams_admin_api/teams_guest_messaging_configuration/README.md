# teams_guest_messaging_configuration

Run from the repository root after setting up [credentials](../../README.md).
Edit the identity and typed request directly in each `main.go`. The
[service API documentation](../../../msteams/teams_admin_api/teams_guest_messaging_configuration/api_docs.md)
describes permissions, routing and the singleton configuration contract.

| Call | Effect |
| --- | --- |
| [List](List/main.go) | Reads the configuration collection |
| [GetByIdentity](GetByIdentity/main.go) | Reads Global explicitly |
| [ListFiltered](ListFiltered/main.go) | Lists and filters identities locally |
| [UpdateByIdentity](UpdateByIdentity/main.go) | Changes AllowMemes on the explicit Global identity |
| [UpdateGlobal](UpdateGlobal/main.go) | Changes AllowMemes using the Global convenience method |

```powershell
go run ./examples/teams_admin_api/teams_guest_messaging_configuration/List
```

Updates affect guest messaging across the tenant. Read and record the original
AllowMemes value with GetByIdentity before running either update. The request
sets only that field: nil omits a property, while a pointer to false sends false.
The SDK sends a sparse PUT and requires HTTP 204; it does not read first or
automatically restore settings. Read back the change, set the example's bool to
the recorded original value, run it again and independently verify restoration.
There are no create/delete operations for this singleton.

Client-secret and certificate lab evidence is described in the service docs;
your identity still needs appropriate consent and Teams permissions. These manual
examples make no new live-qualification claim and do not run the acceptance workflow.

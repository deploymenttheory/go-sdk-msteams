# ai_agents

Run from the repository root after setting up [credentials](../../README.md).
Edit identifiers and typed requests directly in each `main.go`.
See the [service API documentation](../../../msteams/teams_admin_api/ai_agents/api_docs.md)
for permissions, routes and server restrictions.

| Call | SDK method | Effect |
| --- | --- | --- |
| [List](List/main.go) | `List` | Reads one page of configurations |
| [GetById](GetById/main.go) | `GetByID` | Reads one configuration |
| [Create](Create/main.go) | `Create` | Creates a configuration |
| [UpdateById](UpdateById/main.go) | `UpdateByID` | Replaces all configuration fields |
| [DeleteById](DeleteById/main.go) | `DeleteByID` | Deletes a configuration |
| [QueryPlatformAgents](QueryPlatformAgents/main.go) | `QueryPlatformAgents` | Reads one catalog page |
| [ListKnowledgeContainers](ListKnowledgeContainers/main.go) | `ListKnowledgeContainers` | Reads knowledge-container URLs; delegated auth required |
| [DeleteKnowledge](DeleteKnowledge/main.go) | `DeleteKnowledge` | Permanently deletes knowledge; delegated auth required |

Example: `go run ./examples/teams_admin_api/ai_agents/List`

Configuration IDs come from List/Create and differ from the provider's AgentID.
Use the documented case-sensitive MicrosoftCopilotStudio agent type and existing
provider/tag-template identifiers. UpdateById replaces all fields: read the
configuration first, preserve values you do not want changed, and note that a nil
target clears its existing value. Verify Create/Update with GetById. Remove only
configurations created for your manual test, then verify absence; reconcile an
uncertain create with List before trying again. These calls do not associate
resource accounts or establish that a provider agent is reachable.

List reads one page; AgentCount may exceed the returned items. QueryPlatformAgents
also reads one page: its ProviderID must be a GUID, and the returned continuation
token can be copied into the typed request for another page.

The knowledge APIs use the commercial-cloud MCPS service and require delegated
authentication. The shared config helper currently supplies client-secret
application credentials, which cannot make those calls succeed; the examples
retain the real calls and errors without changing identity or bypassing checks.
Noncommercial clouds are not mapped for these APIs. DeleteKnowledge is permanent
and has no restoration/cleanup operation. Do not use a live meeting's knowledge as
a disposable fixture. Keep returned container URLs and tenant data private.


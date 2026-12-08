# Decision 0001 Client and service composition

Status: accepted architecture from the agreed implementation baseline; production SDK code is delivered by the foundation and resource tickets. Implements [ARCH-01](https://github.com/deploymenttheory/go-sdk-msteams/issues/21).

## Context

MicrosoftTeams 8.1.0 exposes management operations through multiple backend families and also exports local object constructors. A single Graph wrapper cannot account for the full management surface. The agreed reference is the [Jamf SDK at 25714da5](https://github.com/deploymenttheory/go-sdk-jamfpro-v2/tree/25714da557956da9e317f725ca3d22e8818ec77e); its composition and response conventions apply, while its endpoints, RSQL, token keep-alive and server-version assumptions do not.

## Decision

The module is `github.com/deploymenttheory/go-sdk-msteams`. The public `msteams` package lives in `msteams/` (import `github.com/deploymenttheory/go-sdk-msteams/msteams`) and owns construction and service wiring. Go source and its package tests belong under that directory, not the repository root. It exposes `NewClient(authConfig, options...)` and `NewClientFromEnv(options...)`, returning a concrete client and error. Options validate configuration; construction does not authenticate or perform network discovery. Environment loading occurs only in the explicit environment constructor. Explicit options are applied after loaded configuration and validated together.

The root has `GraphAPI` and `TeamsAdminAPI` service collections. The collections group typed resource services; they do not contain transport implementations. Resource packages follow `msteams/graph_api/<resource>` and `msteams/teams_admin_api/<resource>`, with models, methods, tests, mocks and `api_docs.md`. Package identifiers use ordinary Go naming; established directory names preserve the requested Jamf layout.

The root injects a shared `client.Client` request-building interface into services. It retains one transport/authentication session per client. Service constructors perform local wiring only. No `init` authentication, mutable global client, service locator or DI framework is permitted. Shared wire primitives belong in narrowly named packages beneath `shared`, not in resource packages imported by the transport.

Allowed dependency direction:

```text
msteams root -> resource services -> client interface and request types
             -> client transport -> auth provider contract
             -> config           -> auth/configuration types
resource services -> narrowly scoped shared model primitives
local builders -> local model and validation types
```

`client`, `auth`, `config` and `shared` must not import the root or a resource service. A resource must not import the root to reach another service. Cross-service operations receive explicit dependencies or share pure model types; the root wires them. This makes the package graph acyclic without a runtime registry.

## Public interface conventions

This is a **resource CRUD SDK**. Resource services expose `Create`, `GetById`,
`UpdateById`, `DeleteById` and `List` where those operations are supported by the
evidenced service. These method names also apply when the backend calls its
identifier an Identity; wire field names and identifier formats remain unchanged.
Use the exact `Id` spelling in method names without duplicate `ID` or `Identity`
aliases. Singleton resources use `Get` and `Update`. A list returns a collection/page and remains distinct from
reading one identified resource. Methods take typed inputs and return typed results,
Resty response metadata and errors under the conventions below.

Specific actions remain explicit methods: for example `Archive`, `Unarchive`,
`CreateFromGroup`, `UploadPicture`, `PromoteOwner` or `DemoteOwner`. Model membership
as a resource with its own supported create/read/update/delete/list operations.
An action is not automatically a CRUD update merely because it uses POST or PATCH.
Local builders remain pure constructors rather than remote create operations.

SDK methods expose the underlying resource operations. Creation and mutation
must not embed resource GETs, identifier searches, hydration or cleanup. Callers
compose separate group creation, teamification and subsequent reads when needed.
Those sequences are not atomic; callers retain returned identities and decide
how to recover. Authentication and required cached route discovery remain shared
transport responsibilities.

The 2026-12-08 pilot applies this decision to Graph `team`, removal of
`team_management`, and Teams Admin `teams_messaging_policy`. The composition
service is deleted without a replacement workflow package. The next batch applies
the same pattern to Graph `channel` and `team_operation`, removes
`team_user_management`, `channel_user_management` and `shared_channel_management`,
and simplifies Teams Admin `teams_meeting_policy`, `teams_client_configuration`,
`teams_guest_meeting_configuration`, `teams_meeting_configuration` and
`teams_byod_and_desks_policy`. Method naming is aligned across both batches.
The following ten-service batch applies direct updates and the same naming to
`teams_app_permission_policy`, `teams_app_setup_policy`,
`teams_app_policy_configuration`, `teams_calling_policy`, `teams_call_hold_policy`,
`teams_channels_policy`, `teams_files_policy`, `teams_feedback_policy`,
`teams_recording_roll_out_policy` and `teams_notification_and_feeds_policy`.
App lists are caller-supplied replacements; SDK list-edit objects and preparation
reads are removed. Other services retain their existing behavior until their
subsequent rollout.

Document the supported CRUD/list/actions, typed models, identifiers and error
handling in the resource API docs. Do not invent routes or unsupported stubs to
fill every CRUD cell. Local builders are pure constructors.

Ordinary unit tests cover individual operations and their exact request sequences,
including omission/null/false/empty values, paging, cancellation and retry safety.
Caller-owned sequences are exercised in acceptance tests. Service JSON fixtures and real-tenant acceptance tests provide regression
coverage. No command/parameter-set ledger or separate contract framework is needed.
PowerShell method names and pipeline shapes do not determine the Go service API.

Illustrative shapes below establish signatures, not unverified endpoint routes or complete resource schemas:

```go
// Root constructors.
func NewClient(authConfig *AuthConfig, options ...ClientOption) (*Client, error)
func NewClientFromEnv(options ...ClientOption) (*Client, error)

// A Graph resource service.
func (s *Teams) GetById(ctx context.Context, id string) (*ResourceTeam, *resty.Response, error)
func (s *Teams) Create(ctx context.Context, request *RequestTeam) (*OperationReceipt, *resty.Response, error)
func (s *Teams) UpdateById(ctx context.Context, id string, request *RequestTeamUpdate) (*resty.Response, error)
func (s *Teams) DeleteById(ctx context.Context, id string) (*resty.Response, error)
func (s *Teams) List(ctx context.Context, request *RequestTeamList) (*ResourceTeamPage, *resty.Response, error)
func (s *Teams) Archive(ctx context.Context, id string, request *RequestTeamArchive) (*OperationReceipt, *resty.Response, error)
func (s *Teams) GetOperationById(ctx context.Context, teamID, operationID string) (*OperationResource, *resty.Response, error)

// A Teams administration resource service.
func (s *MessagingPolicies) GetById(ctx context.Context, id string) (*ResourcePolicy, *resty.Response, error)
func (s *MessagingPolicies) UpdateById(ctx context.Context, id string, request *RequestPolicy) (*ResourcePolicy, *resty.Response, error)
```

The actual API response determines whether creation returns a resource or a typed
submission receipt and whether a mutation returns a resource or only response
metadata. Receipts contain server identities and locations without synthetic
status or polling methods. Explicit operation GETs return the actual server
resource. Preserve Resty responses when decoding a body or receipt fails. Deletes
with no resource return `(*resty.Response, error)`. `List` reads one page; explicit
`ListAll` methods and pagers traverse pages and preserve partial failures. All
remote calls take `context.Context` first; local validation returns errors rather
than panicking.

Root type aliases can expose configuration conveniences without moving ownership into the root. Request and response models are distinct. Where PATCH semantics distinguish missing from null, use a field representation with explicit presence and null state; a lone `*T` cannot represent all three states. False, zero and empty collections must survive when explicitly supplied. Unknown response fields should not break ordinary decoding, while tests retain meaningful known-field and raw-response checks.

## Three representative call paths

1. **Graph team read:** `Client.GraphAPI.Teams.GetById` validates identity, builds a Graph backend request, then shared transport selects the Graph audience, sends HTTP and decodes the typed result/error. It never requests a Teams token simply because both services share a root client.
2. **Teams policy update:** `Client.TeamsAdminAPI.TeamsMessagingPolicies.UpdateById` encodes the supported policy request. The Teams backend adapter resolves its approved route/envelope and the transport obtains the Teams audience token. Policy grant/assignment remains a separate operation where the baseline exposes it.
3. **Local attendant builder:** a resource-package constructor such as `NewPrompt(...)` returns a validated typed value for use in a later request. It does not accept a client, require authentication, allocate a background worker or send HTTP. Runtime SDK consumers never invoke PowerShell.

## Consequences and verification

Consumers get the requested Jamf-style typed services and Resty response metadata. Resty is therefore a public compatibility dependency; changing its major version requires API review. Service tests replace the injected request boundary, and transport tests use controlled HTTP servers.

FND-01/FND-02 must compile the module and representative examples and verify the import graph. Resource tickets must demonstrate meaningful validation and error cases and no HTTP calls for local constructors. Use the compiled examples and actual test results to assess delivered behaviour.

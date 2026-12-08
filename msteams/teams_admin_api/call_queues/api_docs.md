# Call queues

Use `sdk.TeamsAdminAPI.CallQueues` for Teams call queues. Operations use the
shared client/auth/transport controls through the ConfigAPI backend and need
no PowerShell runtime. Constructing the root client or this service performs
no network I/O.

| Resource method | PowerShell command | Wire operation | Declared successful statuses |
| --- | --- | --- | --- |
| `List(ctx, options)` | `Get-CsCallQueue` | GET `/Teams.VoiceApps/callqueues?FilterInvalidObos=False[&First=&Skip=&ExcludeContent=&NameFilter=&SortBy=&Descending=]` | 200 |
| `ListAll(ctx, options, limits)` | Explicit SDK traversal | Repeated list GETs using `First` and advancing `Skip` by the returned item count | 200 per page |
| `GetById(ctx, identity)` | `Get-CsCallQueue -Identity` | GET `/Teams.VoiceApps/callqueues/{identity}?FilterInvalidObos=False` | 200 |
| `Create(ctx, settings, options)` | `New-CsCallQueue` | POST `/Teams.VoiceApps/callqueues[?channelUserObjectId=]` | 200, 201 |
| `UpdateById(ctx, identity, settings, options)` | `Set-CsCallQueue` | PUT `/Teams.VoiceApps/callqueues/{identity}[?channelUserObjectId=]` | 200, 204 |
| `DeleteById(ctx, identity)` | `Remove-CsCallQueue` | DELETE `/Teams.VoiceApps/callqueues/{identity}` | 200, 204 |

Every method takes a context and returns the actual Resty response alongside
its value/error. Reads are replay-safe; writes are never replayed
automatically. Any other HTTP status is an `*client.APIError`; an undeclared
success status is `ErrResponse`. Invalid input fails with `ErrInput` before
discovery or credentials are used.

## Complete inventory traversal

`List` returns one page. `ListAll` explicitly collects offset pages through the
same ConfigAPI discovery/authentication path, retaining filters, sort order and
the initial `Skip`. A nil `First` selects 25; a bound `First` must be positive.
Short pages continue because the server may cap a requested page; an empty page
ends traversal. The caller's options are copied and never advanced in place.

Pass `client.PagingOptions` to bound collection. Only `MaxPages` and `MaxItems`
configure traversal: zero selects 1,000 pages and 100,000 items. Style must be
zero or `OffsetPaging`, Parameter empty and ExpectedStatus zero or 200. The
`client.ListResult[*CallQueue]` retains complete preceding pages and the last
HTTP response when a later request, decode or limit check fails. Never treat a
non-nil error as complete success. A page that exceeds `MaxItems` is not appended.

Missing queue identities fail decoding; repeated identities within or across
pages fail with `client.ErrContinuationLoop` rather than duplicating inventory.
Traversal is not a transactional snapshot: concurrent queue changes can make an
offset list inconsistent. Use an appropriate change window and caller context.

## Missing queues

An unknown or deleted identity is HTTP **400** with code `100001`
(`CallQueue_IdentityInvalid`), not 404, for both get and delete.

## Settings and updates

`Settings` is the create and update body. Nil fields are omitted, blank strings
are omitted as the module removes them, and a non-nil empty list is sent as
`[]`. Actions, routing methods and `NoAgentApplyTo` are integers; use the
package constants (`RoutingLongestIdle`, `OverflowForward`, …).

The service replaces the whole queue on update. `Set-CsCallQueue` reads the
queue and fills every unchanged property from it; do the same with
`CallQueue.Settings`:

```go
queue, _, err := sdk.TeamsAdminAPI.CallQueues.GetById(ctx, id)
settings := queue.Settings()
settings.AgentAlertTime = &alert
_, _, err = sdk.TeamsAdminAPI.CallQueues.UpdateById(ctx, id, settings, nil)
```

`Settings()` copies resource IDs (`WelcomeMusicResourceId` →
`WelcomeMusicAudioFileId`, `MusicOnHoldResourceId` →
`MusicOnHoldAudioFileId`, `OboResourceAccounts` → `OboResourceAccountIds`) and
reduces action targets to their identifiers. The update reply carries only
diagnostics, so `UpdateById` usually returns a nil queue; read it back with
`GetById`.

## Local rules

As in the module:

- `Name` is required for create and update.
- `*ActionCallPriority` applies only when the matching action is Forward
  (0–5, 0 = default 3); otherwise it must be 0.
- `AutoRecordingTemplateID` requires `ConferenceMode` not set to false.
- Create with `RoutingLongestIdle` forces `PresenceAwareRouting` false.

PowerShell's renamed parameters map to wire names: `PresenceBasedRouting` →
`PresenceAwareRouting`, `ChannelId` → `ThreadID`. `-LineUri` and `-Agents`
are not sent by the module and have no SDK field. `WriteOptions` carries the
`channelUserObjectId` query for channel-connected queues.

## Response fields

`CallQueue` types common properties and keeps every property, including
nulls and unknown ones such as `ETag`, in `RawFields`.

[Manual examples](../../../examples/teams_admin_api/call_queues/README.md) provide one program per public remote method. Run from the repository root; authentication is loaded from the ignored `examples/config.local.json`. The examples supply typed inputs and call the selected method once.

# Schedules

Use `sdk.TeamsAdminAPI.Schedules` for auto attendant schedules (fixed
date-time ranges and weekly recurrent hours), the service's range validation
drafts, and auto attendant holiday export and import. Operations use the shared
client/auth/transport controls through the ConfigAPI backend and need no
PowerShell runtime. Constructing the root client or this service performs no
network I/O.

| Resource method | PowerShell command | Wire operation | Declared successful statuses |
| --- | --- | --- | --- |
| `List(ctx, options)` | `Get-CsOnlineSchedule` | GET `/Teams.VoiceApps/schedules[?First=&Skip=&…]` | 200 |
| `GetByID(ctx, id)` | `Get-CsOnlineSchedule -Id` | GET `/Teams.VoiceApps/schedules/{id}` | 200 |
| `Create(ctx, request)` | `New-CsOnlineSchedule` | POST `/Teams.VoiceApps/schedules` | 200, 201 |
| `UpdateByID(ctx, id, schedule)` | `Set-CsOnlineSchedule -Instance` | PUT `/Teams.VoiceApps/schedules/{id}` | 200 |
| `DeleteByID(ctx, id)` | `Remove-CsOnlineSchedule` | DELETE `/Teams.VoiceApps/schedules/{id}` | 200, 204 |
| `NewDateTimeRange(ctx, start, end)` | `New-CsOnlineDateTimeRange` | POST `/Teams.VoiceApps/schedules/schedules/date-time-ranges/draft` | 200 |
| `NewTimeRange(ctx, start, end)` | `New-CsOnlineTimeRange` | POST `/Teams.VoiceApps/schedules/schedules/time-ranges/draft` | 200 |
| `ListHolidays(ctx, autoAttendantID, options)` | `Get-CsAutoAttendantHolidays` | GET `/Teams.VoiceApps/auto-attendants/{id}/holidays?ResponseType=0[&Years=&Names=]` | 200 |
| `GetHolidaysContent(ctx, autoAttendantID)` | `Export-CsAutoAttendantHolidays` | GET `/Teams.VoiceApps/auto-attendants/{id}/holidays?ResponseType=1` | 200 |
| `ImportHolidays(ctx, autoAttendantID, content)` | `Import-CsAutoAttendantHolidays` | PUT `/Teams.VoiceApps/auto-attendants/{id}/holidays` | 200 |

Every method takes a context and returns the actual Resty response alongside
its value/error. Reads are replay-safe; writes, including the drafts, are never
replayed automatically. Any other HTTP status is an `*client.APIError` (a
missing schedule or auto attendant is HTTP 404 with code `100004`); an
undeclared success status is `ErrResponse`. Invalid input fails with `ErrInput`
before discovery or credentials are used.

## Schedule bodies

`CreateRequest` takes exactly one of `FixedSchedule` or
`WeeklyRecurrentSchedule`; the module refuses a schedule with neither, and so
does `Create`. Empty weekdays are omitted from the body and an empty fixed
schedule is sent as `"DateTimeRanges": []`, as in the module.

`UpdateByID` replaces the schedule. Read it with `GetByID`, change it and pass
it back: the body carries `Name`, `Type` and the populated schedule part. `ID`
and `AssociatedConfigurationIDs` are read-only and are not sent; schedules are
attached to auto attendants through the auto attendant itself.

Range values are the service's text. Fixed ranges use `yyyy-MM-ddTHH:mm:ss`
and weekly hours `hh:mm:ss`, with `1.00:00:00` for the end of the day.
`Schedule.Type` is `TypeFixed` or `TypeWeeklyRecurrence`; other values are kept
as received. Response models keep nil for absent or null fields and retain
every service property in `RawFields`.

## Range drafts

`New-CsOnlineDateTimeRange` and `New-CsOnlineTimeRange` are not local
constructors: the module posts the text to the service, which validates and
normalizes it without storing anything. `NewDateTimeRange` accepts
`d/M/yyyy H:mm`, `d/M/yyyy` or `yyyy-MM-ddTHH:mm:ss`, read day-first; a nil end
ends the range at the start of the following day. The reply uses
`dd/MM/yyyy HH:mm`, which is returned unchanged; convert it before using it in
a fixed schedule. An invalid range is an HTTP 400 with a provider error code
such as `TimeRange_InvalidTimeRangeBound`.

## Holidays

`HolidayOptions.Years` and `Names` filter the visualisation. They are joined
into one query value exactly as the module's generated client does it, which
escapes every item after the first twice. `GetHolidaysContent` returns the
exported file bytes and `ImportHolidays` sends them back; per-holiday import
outcomes are in `HolidayImportResult.Statuses` (the service's
`DataTimeRanges` spelling is mapped to `DateTimeRanges`).

Import is additive: a destination call flow or schedule with the same name
causes that CSV row to be skipped. It does not replace existing holidays.
Successful rows create a holiday schedule and a default call flow with no
greeting that disconnects the call. Inspect each row's explicit `Succeeded`
value, then read the attendant, schedule and holiday visualization back;
HTTP 200 alone does not prove every row succeeded. See Microsoft's
[Import-CsAutoAttendantHolidays](https://learn.microsoft.com/powershell/module/microsoftteams/import-csautoattendantholidays)
contract.

The input has a header such as `HolidayName,StartDateTime1,EndDateTime1`
followed by the holiday name and date ranges. The import documentation refers
to the [New-CsOnlineDateTimeRange](https://learn.microsoft.com/powershell/module/microsoftteams/new-csonlinedatetimerange)
formats, `d/m/yyyy H:mm` and `d/m/yyyy`; successful ISO input on the separate
range draft route does not establish the CSV parser's accepted formats.

`TestAccOwnedHolidayImport` prepares one new unassigned attendant and imports
one uniquely named holiday. It requires the pinned PowerShell read oracle,
journals the implicit schedule before import, and deletes the dependent
attendant before that schedule. It checks per-row success, persisted IDs,
the generated disconnect flow and exported CSV semantics without capturing
opaque bytes. This case is prepared for tenant execution; offline fixtures
do not establish live import or effective voice qualification.

The input precursor in [PR371](https://github.com/deploymenttheory/go-sdk-msteams/pull/371)
passed [tenant run 47453690144](https://github.com/deploymenttheory/go-sdk-msteams/actions/runs/47453690144)
at source `85cc096012c59e77edae10582265c993fb331d18`, including service cleanup
and aggregate checks. On the existing owned schedule/attendant composition,
the export matched bounded UTF-8 CSV (with optional UTF-8 BOM), one holiday
row whose name matched the bound holiday visualization, and the expected
day-first date boundaries. The source checked the linked schedule's retained
and typed association arrays against the exact owned attendant, explicit
empty arrays after independently confirmed attendant absence, and an exact
filtered lookup using `First=2`, `Skip=0` followed by explicit empty results
at `Skip=1`. This establishes those assertions for that fixture and stacked
source; it does not establish every accepted formatting variant.

The import case preserves that precursor unchanged. Actual import request
acceptance, per-row result fields, default-only attendant baseline,
importer-generated flow/name representation, and implicit-schedule behavior
after attendant deletion or a lost import reply remain unqualified. The CSV
uses a new journal-owned name; it does not blindly replay an existing export
into a destination with a same-named holiday. No successful import or voice
behavior is inferred from the precursor's export/read qualification.

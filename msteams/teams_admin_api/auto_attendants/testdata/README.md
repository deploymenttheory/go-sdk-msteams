# Auto attendant response fixtures

This directory includes sanitized tenant responses used by the SDK wire
regressions. `authored_draft_group_dial_scope.json` is an authored positive
response for the existing `DialScope` model and `DialScope` envelope. Its
`Type` value is illustrative, not a newly established enum or a captured
successful tenant draft. It tests the POST route, native cmdlet header,
`GroupIds` request body and nested response decoding. The dedicated live
case separately compares bound group IDs and nullable type with the pinned
PowerShell builder; it does not capture the private group response.

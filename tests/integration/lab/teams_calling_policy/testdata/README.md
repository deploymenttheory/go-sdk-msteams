# Calling group recovery fixtures

`group_assignment.json` is synthetic JSON for the typed group assignment projection. It contains no tenant data and drives ownership, refused foreign assignments, and cleanup ordering regressions.

`user_baseline_synthetic.json` is synthetic source-aware Calling user JSON, not a tenant capture. It exercises ordered Direct/Group rows, null versus empty references, nullable source policy type and preservation of a private future field. The read-only baseline intentionally exports no live user assignment payload.

`user_assignment_synthetic.json` is synthetic sole-Direct Calling assignment JSON for null-clear, foreign/mixed source refusal, optional getter presence and guarded policy cleanup regressions. Its opaque reference is deliberately not an ownership whitelist. Live user assignment responses are not captured.

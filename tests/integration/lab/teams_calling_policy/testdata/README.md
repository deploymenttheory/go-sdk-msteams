# Calling group recovery fixtures

`group_assignment.json` is synthetic JSON for the typed group assignment projection. It contains no tenant data and drives ownership, refused foreign assignments, and cleanup ordering regressions.

`user_baseline_synthetic.json` is synthetic source-aware Calling user JSON, not a tenant capture. It exercises ordered Direct/Group rows, null versus empty references, nullable source policy type and preservation of a private future field. The read-only baseline intentionally exports no live user assignment payload.

# Call template fixtures

`history_get.json` and `history_update.json` are sanitized tenant responses used
by the ordinary shared-history lifecycle and these replay regressions.

`ambiguous_update_503.json` and `ambiguous_update_429.json` are synthetic error
responses. They exercise a single ambiguous replacement failure with the actual
shared-history replacement payload, preserving status/body/diagnostics and the
429 Retry-After header. They do not claim those service codes were observed in a
tenant. The transport-loss test consumes the same JSON request before losing its
reply, and requires one submission without inventing an HTTP receipt. A separate
GET503-then200 case verifies reads still retry and return the actual typed fixture.

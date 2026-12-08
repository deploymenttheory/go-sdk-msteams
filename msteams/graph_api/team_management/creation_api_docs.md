# Team-management creation

`Create(ctx, CreateRequest)` resolves the owner, posts one Microsoft 365 backing
group, then sends one teamification PUT. A supplied owner UUID needs no user read;
an empty owner explicitly selects the current delegated user. Name lookup remains
the `DirectoryUsers.Resolve` workflow. Supply `MailNickname` to choose an alias;
omitting it generates one locally without availability probes.

The request retains ordinary, education-class, and education-PLC group templates
and their source wire settings. Education-class creation supplies hidden membership
and rejects an explicit visibility. Required fields are validated before I/O.
Team settings preserve pointer-based false values and the five source containers.

`MigrateGroup(ctx, id)` reads the backing group and sends teamification once.
Both methods return actual group/team resources with the HTTP response separately.
If teamification fails, the created or read group remains available in the result.
There is no group-availability GET between creation and teamification, resource
readback, application-level retry, polling, deletion, or recovery token.

The caller decides how and when to reconcile a failed or asynchronous service
operation. Use explicit native reads and actions with the retained group ID.

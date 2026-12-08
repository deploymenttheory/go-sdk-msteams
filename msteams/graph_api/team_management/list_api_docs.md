# Team-management discovery

`ListAll(ctx, ListOptions, client.PagingOptions)` explicitly composes discovery
and resource reads. A nil `User` selects tenant group discovery; an empty user
selector selects the delegated user, and another selector resolves that user
before listing joined teams. Display-name, alias, visibility, and archive filters
retain their source semantics.

Tenant discovery uses the supported beta group search/filter routes. User discovery
uses joined teams. Each candidate is read as its backing group and native team;
the result exposes both resources and their nullable/future fields. Missing fields
required for a requested filter return `ErrFilterUnavailable`.

Paging limits are explicit. A later discovery/read/decode failure returns the
completed prefix and error. No worker, batch retry, polling, or stage ledger is
created. The HTTP response and page count use the standard `client.ListResult`.

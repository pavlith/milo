# Knowledge foundation

## K01 — stable resource identity

Milo retains Core independence: each plugin owns its domain records, storage,
validation and mutations. A future Knowledge module will own cross-resource
links and authorized, rebuildable projections rather than open plugin databases.

The additive SDK contract defines ResourceRef as {owner, type, id} in both Go
and TypeScript. The canonical address is milo://owner/type/id. Owners use the
existing dotted lowercase namespace (up to 90 ASCII characters); types are
lowercase names beginning with a letter, with digits and hyphens (up to 64).
IDs are opaque, case-sensitive, 1–256 ASCII characters, starting with an
alphanumeric character and continuing with alphanumerics or . _ ~ : -.
Providers with other native identifiers must issue stable opaque IDs. No
percent decoding, path normalization, query, fragment or session ID is allowed.
Use the structured reference on the wire and the URI for display or stable keys.

ResourceRef is not an ActionReference, an editor route or a permission grant.
Only the owner can resolve the object, determine its current existence and
authorize operations. A future host registration binds owner identity to the
trusted module or plugin session, never to a caller-supplied owner string.
Existing API v1 messages and plugin databases are unchanged. No new grants,
runtime handlers or indexing behavior are introduced in K01.

Go exposes protocol.ResourceRef, Valid, URI and ParseResourceRef. TypeScript
exposes ResourceRef, validResourceRef, resourceURI and parseResourceRef from
the SDK root. Both test suites use the same canonical fixtures.

Verification: shared contract tests added. SDK, frontend and Linux CI checks
remain pending; no native application behavior changes in this increment.

## Subsequent increments (proposed)

| Stage | Scope |
| --- | --- |
| K02 | Optional native Knowledge service, SQLite migrations, resource registration and owner-scoped resolution |
| K03 | Cross-resource relations and backlinks; project existing plugin-owned links without duplicating authority |
| E01 | Shared editor package using selected Huly/Tiptap patterns, after dependency and license review |
| D01–D04 | Documents plugin, durable block identity, typed collections and embedded views using existing View components |
| K04–K06 | Local graph view, full-text and optional vector indexing with explicit source scopes and deletion |
| AI06+ | Opt-in persistent chat and memory, bounded knowledge retrieval with provenance and existing approval flow |
| K07 | Hybrid retrieval and graph traversal for AI context |

Linux Desktop is the active target; Android remains frozen. Keep new contracts
additive and provider-owned, and avoid copying AGPL SiYuan implementation into
MIT code. Huly-derived code requires a separate applicable license review.

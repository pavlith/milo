# P04 — Pages Primary Sidebar

Linux Desktop is the target. [Pages foundations](pages.md) and
[Workbench sidebar ownership](../../WORKBENCH.md#sidebar-responsibilities) apply.
Nootion `develop` at `13d4f36b40e92ed3a864e45da29fba5700483753`
([reference](https://github.com/btronquo/Nootion/tree/develop)) was inspected for
row density, disclosure/icon columns, inline rename, stable action slots,
three-zone drops, favorites and collapse/resize behavior. No AGPL implementation
was copied into Milo; shared Svelte components own the implementation.

## Delivery

| Stage | Status |
| --- | --- |
| P04a Structure | Existing unified sections retained; fixed footer/content scrolling under verification |
| P04b Rows | Shared navigation/tree rows, action slots and inline edit under verification |
| P04c Creation | Stable-ID creation and retry-safe opening under verification |
| P04d Actions | Shared Pages action service and owner-scoped Workbench status/Graph routes under verification |
| P04e Rename | Atomic content-revision rename implemented; inline keyboard/focus verification pending |
| P04f Tree ordering | Schema 10, stable-neighbor positioning and cursor invalidation implemented; drag UI verification pending |
| P04g Favorites | Persistent ordering and paginated backend implemented; gesture verification pending |
| P04h State | Bounded branch/pagination state and deferred scroll restoration under verification |
| P04i Layout | Workbench retains PaneForge width, collapse and keyboard ownership; audit pending |
| P04j Audit | In progress |
| P04k Trash | Recoverable page/folder backend implemented; UI and acceptance verification pending |

## Storage and resource integrity

Schema 10 adds persistent sibling positions with deterministic backfill from
previous folder/title ordering, favorite positions, revision epochs and
recoverable trash. Content, tree and page-option revisions remain independent.
Moves use `beforeId`/`afterId`, the moving tree revision and the neighbor revision;
all validation, cycle/depth checks and rank updates run inside one transaction.
Tree/favorite pagination rejects stale epochs instead of skipping entries after
concurrent changes. Rename updates only title/key, revision and timestamp and
keeps the existing body and block catalog; content locks remain enforced.

Trash retains document bodies and page options outside all active resource
queries, deactivates block projections and publishes the existing Knowledge
change feed. Children are promoted, not deleted. Restore reactivates the same
resource IDs and block reservations, restores metadata and reattaches only
unchanged children. An unavailable original parent falls back to root.
Purge removes retained content/recovery/options after confirmation, keeping
identity tombstones and block reservations; children remain available.
Folders have retired identity reservations too. Record-owned bodies remain
protected by their existing lifecycle boundaries.

`task --dir plugins/pages test` passed after the storage changes, including
schema-9 migration, stable-neighbor moves, stale cursors/revisions, rename/body
preservation, locks, 55 favorites, trash/restore/purge and foreign-key checks.
Frontend, packaging, native/browser acceptance and CI are still pending for
this increment; no visual acceptance is claimed here.

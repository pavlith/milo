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
| P04a Structure | Implemented: shared sections, independent scrolling and fixed footer |
| P04b Rows | Implemented: opt-in compact geometry, fixed icon/action columns, focus/hover/menu states |
| P04c Creation | Implemented: persistent IDs, title focus and retry-safe create/open |
| P04d Actions | Implemented: shared action service, canonical links and existing Graph/Workbench routes |
| P04e Rename | Implemented: atomic revision-checked rename and shared inline input with Enter/Escape and retained errors |
| P04f Tree ordering | Implemented: schema 10, stable neighbors, three-zone drop, hover expansion and edge scrolling |
| P04g Favorites | Implemented: paginated references, metadata sync, drop-to-favorite and persistent manual order |
| P04h State | Implemented: bounded branches, sections, selection, loaded counts and deferred scroll restoration |
| P04i Layout | Existing Workbench resize/collapse/remembered widths/keyboard ownership retained and audited |
| P04j Audit | Automated/source audit implemented; visual interaction acceptance is blocked by the unavailable browser access host |
| P04k Trash | Implemented: page/folder trash, restore, confirmed purge and preserved descendants |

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
change feed. Children replace the removed item in sibling order, not deleted. Restore uses
surviving neighbor IDs and reactivates the same
resource IDs and block reservations, restores metadata and reattaches only
children whose tree revisions have not changed. An unavailable original parent falls back to root.
Purge removes retained content/recovery/options after confirmation, keeping
identity tombstones and block reservations; children remain available.
Folders have retired identity reservations too. Record-owned bodies remain
protected by their existing lifecycle boundaries.

## UI and lifecycle

Pages opts into compact rows in `PrimarySidebar`; other plugins keep their
existing density. `NavigationItem` owns fixed icon slots (including emoji),
reserved hover/focus actions, context menus and the inline editing slot.
`SidebarInlineRename` focuses/selects the title, commits on Enter, cancels on
Escape, and keeps text on validation/storage failures. Blur leaves the draft
available for an explicit decision. Tree keyboard navigation and F2/Delete
use the shared navigation and tree handlers.

The Page Actions service shares create, duplicate, folder, rename, favorite and
trash operations between callers. Creation persists before opening the editor.
A lost open reply retries the same committed ID, including duplication. New
page routes from Workbench also persist via the same tree-create backend before
editing and use the existing autosave/checkpoint/recovery engine. Clean editor
handoffs release temporary busy protection before opening the next tab.
Dirty checks cover inactive owned tabs too. Record-owned bodies retain canonical
record links and their existing protected lifecycle.

Tree gestures and drop indicators live in View, independent of Pages storage.
Requests carry IDs and revisions rather than partially loaded row indexes.
Expanded branches and loaded counts (up to 768 rows per retained branch) are
restored only as needed. Failed loads wait for retry; removed resources cannot
cause endless loading. State is bounded to the bridge's 2,048-character budget.
The footer remains fixed while the content scrolls. Pages owns neither shell
headings nor pane width, visibility, accounts or global search.

PaneForge remains the single owner of primary/secondary widths, resize handles,
remembered expansion and keyboard toggles. Existing shared focus, constrained
narrow-window layout and reduced-motion disclosure/action styles are retained.
A collapsed-pane hover overlay was not added: the current PaneForge/view
lifecycle has no overlay/peek contract, and duplicating an iframe or maintaining
a second width state inside Pages would violate shell ownership.

## Cleanup and verification

The destructive page-delete and empty-folder-delete UI action routes were
removed in favor of recoverable trash. The old favorite shortcut branch and
its `LIMIT 24` implementation were replaced by paginated favorites. Pages no
longer has a rename dialog or local tree drop CSS. Shared tree/inline editing
components own these interactions. Existing page body, block, collection,
record, Graph and Knowledge identities and lifecycle boundaries remain intact.

Backend tests cover schema-9 migration, stable-neighbor ordering, stale
cursors/revisions, cycles/depth, atomic rename, locks, 55 favorites, trash,
restoration order, concurrent moves and foreign-key integrity. A late staging
checkpoint cannot recreate recovery data after permanent purge. Frontend tests
cover stable-ID retries, duplicate handoff ordering, dirty/cancel guards, owner
boundaries, drag zones/timers/scrolling, keyboard navigation and bounded state.

`task ai:check`, all Core/Desktop/services Go tests, Pages backend race tests,
Workbench production build and all five Linux plugin builds passed during this
increment. Final checks and GitHub CI are recorded below after publishing.

An isolated `task dev:x11` run built all workspace packages and reached
`desktop host started` and `workbench ready` with GTK4/WebKitGTK. It was stopped
without using existing profiles. This proves native startup, not visual
interaction acceptance. Browser inventory returned no browsers and
`The browser access host is unavailable`; no screenshots or theme/drag/focus
visual acceptance are claimed. Temporary preview fixtures were removed.

Latest UX follow-up: the local Sidebar search was removed; Workbench Search
remains the search entry point. Sections use “Recent” / “Drafts” (“Недавние” /
“Черновики”). Trash is a bottom reveal tray that keeps the page tree visible,
with independent scrolling, pointer/keyboard height adjustment, Escape focus
recovery and reduced-motion support. Its disclosure and preferred height are
stored with the sidebar state. Desktop view state now persists through the
existing Workbench profile preferences, rather than only an activation Map.
The latest Pages Go tests, Workbench/Pages Svelte checks (zero warnings/errors),
Pages package build and focused navigation/state/guard tests passed. GitHub CI
will run on the pushed `dev` revision.

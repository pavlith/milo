# Pages workspace roadmap

The Pages plugin owns its local SQLite database. Tiptap JSON is the document body, and `document_blocks` catalogs persistent block identities. The plugin publishes resource resolution, typed relations, content and index changes through the SDK. Graph and Agent consume those contracts through the host. See the [Documents stage](../desktop/documents.md), [Editor foundation](../desktop/editor.md), and [Knowledge stage](../desktop/knowledge.md).

## Baseline on `dev`

- Pages has a nested sidebar, revision-checked document transfers, addressable paragraphs, headings, code and collection embeds, and a shared renderer for standalone and embedded collections. Record-to-block links and rollups already contribute to Graph. Records own lazily materialized page bodies, with canonical record routes and collection-scoped templates.
- `@milo-platform/editor` already has Tiptap 3 with StarterKit, ProseMirror history, resource references, collection node views, resizable tables and a bounded slash menu. Browser and Go validation share identity rules, with stricter schema validation in the editor. Expand both where new node contracts require it.
- `@milo-platform/view` provides table column management, board drag, lists, grids and trees. `@milo-platform/ui` supplies menus, popovers, sheet, toolbar and controls. Keep collection query semantics in backend providers and render provider-agnostic data in View.
- Resource Resolver verifies provider ownership and availability. SDK descriptors, previews, relations, content and index cursors cover discovery and retrieval. P11 needs a provider-owned query and mutation capability in addition to those contracts.
- Nootion's editor separates handle targeting, range selection and commands from the editor host. Its database separates view configuration, row pages and formula evaluation. Milo can use those feature boundaries with its existing Go backend and Svelte components. SiYuan's block references and embedded database model inform stable resource addresses. [Nootion editor](https://github.com/btronquo/Nootion/blob/13d4f36b40e92ed3a864e45da29fba5700483753/docs/EDITOR.md) · [Nootion databases](https://github.com/btronquo/Nootion/blob/13d4f36b40e92ed3a864e45da29fba5700483753/docs/DATABASES.md) · [SiYuan guide](https://b3log.org/siyuan/static/feature0.html)

The [ED editor experience roadmap](../desktop/editor-experience.md) refines P01–P03 without renumbering existing Pages stages or duplicating the shared editor.

## Delivery stages

| Stage | Increments |
| --- | --- |
| P01 Block editor | P01a block actions and stable range operations. P01b drag, clipboard, block selection and formatting UX. P01c rich blocks, media, code, math and table controls. P01d atomic cross-page transfers and resource reconciliation. |
| P02 Page experience | P02a autosave, conflicts and draft recovery. P02b page title, navigation, presentation, favorites, recents and menus. |
| P03 Records as pages | P03a–g record lifecycle, common editor, properties, relations, rollups, Peek, navigation and cloning. P03h collection templates. P03i canonical discovery and verified retrieval. P03j saved-view navigation and regression coverage. See the acceptance status below. |
| P04 Primary Sidebar | [P04a–P04k unified sidebar, ordered tree, inline rename, favorites, state and trash](pages-sidebar.md). |
| AP04 Advanced properties | Typed values, configuration, defaults, conversions, resource-backed editors and computed presentation; retained as a separate future scope. |
| P05 Database UI | P05a saved full-set queries. P05b unified toolbar, inline editing, bulk actions and board interactions. |
| P06 Shared views | P06a table, board, list and gallery behavior. P06b calendar, timeline and charts. |
| P07 Formulas | P07a Go parser, evaluation and dependency graph. P07b authoring UI, sorting, filtering and index extraction. |
| P08 Templates and daily notes | P08a transactional tree cloning and reference remapping. P08b gallery, default record template, journal and capture. |
| P09 Import and export | P09a bounded transfer formats and reports. P09b folder trees, assets, collections and Notion export imports. |
| P10 History and trash | P10a revision snapshots and restore. P10b soft deletion, recovery, purge and retention. |
| P11 Universal Resource Views | P11a provider metadata, bounded queries and access control. P11b embedded views, live refresh, preview and supported edits. |
| P12 Synced blocks | P12a canonical ownership, references and cycle checks. P12b inline editing, detach, history and index reconciliation. |

Each increment ships with tests and verification for its affected consumers. Keep existing profile integrity, permissions, canonical resource URIs and revision checks through schema changes.

### P01a — Block actions

Pages enables a contextual block menu, a button that opens slash commands in a new block, and an empty editor prompt. The menu and Alt+Shift+Arrow keys move whole top-level blocks intersecting the selection. Moving preserves their content, order and IDs. Duplicate recursively clears copied IDs for allocation by the existing save path. Delete leaves an editable paragraph when the document would otherwise become empty. Each operation has an undo boundary.

Verification passed for the shared editor lifecycle tests, Pages Go vet and tests, Pages and Workbench Svelte checks, EN/RU dictionaries, and the Linux Pages package and package layout. A Chromium run on the bundled Pages surface with a simulated host bridge exercised the placeholder, adding a block, keyboard movement and menu duplication. Native Wails interaction remains pending.

### P01b.1 — Drag and text block conversion

The block handle moves the current block range to a top-level boundary in the same editor. The drop indicator previews valid targets. A stale selection or changed document cancels the move. The context menu converts paragraphs and headings in a selection while retaining their IDs, inline marks and references.

Pages Go, Svelte, TypeScript lifecycle and localization checks passed. The Workbench frontend and Linux Pages package built. Chromium with a simulated host bridge exercised the conversion menu and dragged a heading across two blocks with real pointer input. Cross-document transfer, additional clipboard actions, nested block targeting and floating formatting remain pending.

### P01b.2 — Whole-block clipboard

Select Block in the menu or Alt+Shift+A selects a single top-level block. Native copy and cut on a whole-block or whole-document selection include validated Tiptap JSON alongside plain text and HTML. Pages imports the JSON using the existing editor schema and allocates fresh IDs on save. Resource references and collection embed targets survive the copy. A paste at a paragraph with content inserts after that block. A selected block or an empty draft paragraph is replaced.

Editor tests cover copied nested blocks, fresh IDs, references, embeds, invalid input and insertion. Pages Go checks, Pages and Workbench Svelte checks, EN/RU dictionaries and the Linux package layout passed. Chromium exercised selecting, cutting and pasting a heading with native keyboard input. WebKitGTK clipboard verification remains pending.

### P01b.4 — Nested sibling block operations

Block commands now target sibling blocks in the selection's common container.
Within callouts, quotes, columns and other block containers, movement,
duplication, deletion, conversion and background formatting operate on the
selected children. A selection spanning containers operates on the common
ancestor's children. Explicit container node selections continue to act on the
whole container. Moves preserve IDs and selection direction; duplicate and
clipboard copies clear copied identities. Deleting all children leaves an
editable paragraph where the schema permits it.

P01b.5 below extends drag targets across parents. Schema checks reject invalid list
prefixes, column counts and clipboard replacements; generic block operations
do not reorder or delete structural table rows/cells. Cross-page transfers
are extended to nested blocks by P01d.4 below; P01d.3–P01d.6 add explicit
single-move undo/redo across pages.

The editor lifecycle suite passes 37 tests, including seven new nested-operation
regressions for undo/redo, selection, clipboard, schema restrictions, columns
and cross-container ranges. `task ai:check` and the Pages production frontend
build passed with zero Svelte errors/warnings. The final `task pages:verify`
passes all 61 Pages/editor tests. Native Linux pointer/keyboard
acceptance remains pending.

### P01b.5 — Drag across block containers

The block handle can move a selected block or sibling range between compatible
containers in the same editor: into/out of callouts, between columns and through
other schema-valid block boundaries. The shared transaction retains all block
IDs, child order, node selections and backwards text selections. Removing the
last child or a required list paragraph inserts an editable blank when needed.
Undo/redo restores the whole operation, including the source placeholder, in
one history step.

Drop targets use the hovered block's parent, reject self/descendant drops,
inline offsets, invalid positions and structural table operations, and check
both source and destination schemas. The indicator appears only for valid
moves. The prepared transaction is cached for the current editor state and
drop position during the gesture; a document/selection change cancels the drop.
Cross-page transfer continues to use P01d's SQLite operation.

The editor lifecycle suite passes 44 tests, including seven new regressions for
cross-container movement, selection and identity preservation, required list
prefixes, one-step undo/redo, save-time identity allocation, pointer target
resolution and rejected structural targets. `task ai:check`, `task pages:verify`,
the final combined Pages/editor suite (75 tests), Linux Pages packaging and
package-layout verification passed with zero Svelte errors/warnings. Native
Linux pointer acceptance remains pending.

### P01c.1 — Ordinary document tables

The shared editor enables ProseMirror column resizing. Pages adds column insertion, row and column deletion, and header-row toggling. The readonly editor displays persisted widths and excludes resize interactions. The Go and TypeScript validators agree on table-cell spans, alignment and bounded column widths, including zero for an unmeasured column in a merged cell.

Pages Go vet, Go tests, Svelte diagnostics, editor lifecycle tests, localization validation and Linux package assembly passed. Chromium exercised resizing a column with pointer input and adding a column in packaged Pages with a simulated host bridge. Native WebKitGTK acceptance remains pending.

### P01b.3 — Slash menu and floating formatting

The shared editor anchors slash commands near the active block and groups them into text, structure and resources. Existing search matches localized labels and command keywords. Visible options include Lucide icons, and keyboard navigation follows the displayed order and scrolls the active command into view. Bold and italic appear beside a text selection and remain available in the main toolbar at a collapsed cursor.

The root frozen-lockfile install, Pages package assembly, EN/RU checks and Workbench Svelte checks passed. The editor tests cover grouped ordering, localized search and keyboard wrap. Chromium exercised categorized commands and applying bold from the floating toolbar in packaged Pages with a simulated host bridge.

### P01d.1 — Move a saved block to another page

Pages offers an owned-page picker from the block menu on a clean, saved page. Moving an addressable top-level block appends it to the destination and checks both page revisions. Its canonical URI survives. SQLite updates both document bodies and block ownership together. Existing Graph relations and content resolve at the new location, and the same transaction advances the index cursors for both pages and the block. The destination revision advances above the former block revision.

This increment exercises the transaction with the existing addressable block types before the remaining rich blocks are introduced. Clean destination refresh, nested targeting and explicit single-move undo/redo are implemented in the follow-ups below. A dirty destination tab retains its draft and its next save uses the existing revision check.

SQLite tests cover stale revisions, a retry, oversized-destination rollback, retained IDs, containment and reference edges, citation content and index changes. Pages Go and frontend checks, the Workbench Svelte check, Graph and plugin-host tests, EN/RU checks, and package assembly and verification passed. Chromium exercised selecting a destination and reloading the source in the packaged UI with a simulated host bridge.

#### P01d.2 — Clean destination refresh

Activation data-change events now check the revision of an open saved page and
read its body only when a newer revision exists. This updates clean destination
pages after a block transfer without reopening their tab. Dirty pages, recovery,
active saves/checkpoints, embedded drafts and active picker/form interactions
cannot be replaced. The same clean identity/revision guard is checked after
each asynchronous read, so edits or navigation during a transfer retain their
current content. Disposing the editor cancels the request. Template editors
retain their separate storage and refresh semantics.

`task pages:verify` passed: Go vet/tests, zero Svelte errors/warnings and 54
Pages/editor tests, including six refresh tests for unchanged revisions,
dirty/new pages, editing/navigation races, cancellation and invalid replies.
`task ai:check`, the Pages production frontend build and documentation
validation also passed.
Native Linux multi-tab interaction acceptance remains pending.

#### P01d.3 — Revision-pinned move undo

The source editor offers Undo move to page for its latest successful transfer.
The in-memory receipt keeps the original sibling position, block ID and the
post-commit revisions of both pages, without retaining document content. Undo
uses the same owned block-move action with an explicit destination placement.
Both document bodies, block ownership and index changes update in one SQLite
transaction. Moving back retains the block's canonical address and advances
revisions. For a sole-block source, undo replaces only the generated empty
paragraph, restoring the original shape.

Any changed revision, missing/deleted page, lock, invalid position or nonempty
replacement rejects the operation without publishing partial index changes.
Unsaved edits, checkpoints, recovery and active editor forms disable the button.
The action has EN/RU feedback. This is one explicit undo in the current mounted
source editor, separate from ProseMirror history; it does not persist across
closing/restarting the editor. P01d.6 below adds redo to this same bounded history.

`task pages:verify` passed with zero Svelte errors/warnings and 64 Pages/editor
tests. Backend regressions cover original order and sole-block restoration,
canonical ownership, replay rejection, stale revisions, locks, deletion,
invalid placement and transaction rollback. `task ai:check`, the Pages
production frontend build and documentation validation passed. Native Linux
multi-tab undo acceptance remains pending. Targeted move/undo backend tests
also passed under the Go race detector.

#### P01d.4–P01d.6 — Nested transfers, restoration and redo

- P01d.4: the block menu can transfer a standalone addressable block from a
  nested container to another page. All descendant identities move with it.
  Empty source containers retain an editable paragraph, and list/task items
  retain their required paragraph prefix. Structural columns and task items
  cannot be detached into the page root. Tables keep their rows and cells.
- P01d.5: undo receipts retain the original parent path and sibling position.
  Paths resolve only inside a transaction pinned to both document revisions;
  the host never treats them as resource identity. Undo replaces only the
  generated blank at that position, retaining all other siblings. Unknown,
  oversized, inline or structural target paths and invalid list prefixes fail
  atomically. No profile migration or new SDK contract is required.
- P01d.6: successful undo produces a revision-pinned redo receipt from the
  live donor before committing. The same source editor can alternate Undo
  and Redo for its latest transfer. A new successful transfer replaces that
  history; unmount/restart clears it. This remains separate from text undo.
  Missing, foreign, changed or cancelled donor reads dispatch no mutation;
  a failed transaction retains the previous receipt and reports EN/RU feedback.

Regression coverage includes callout and quote bodies, nested subtrees,
columns, toggle bodies, list prefixes, table cells, complete body restoration,
redo, ownership, stale receipts, invalid paths and foreign-key integrity.
`task ai:check`, `task pages:verify` (68 Pages/editor tests, zero Svelte
errors/warnings), targeted move/undo/redo backend race tests and
`task pages:package` plus package-layout verification passed. The initial invalid-path regression exposed an
inline-container insertion gap; explicit container and standalone-node checks
now reject that route and invalid list prefixes before committing.
Native Linux pointer/keyboard and multi-tab acceptance remain pending.

### P01c.2 — Text color, highlight and block background

Pages exposes a themed palette in the shared formatting controls. Text color and highlight format a text range. Background applies to selected top-level paragraphs, headings and code blocks. The editor and backend accept the same palette values. The shared renderer uses theme tokens and stored values survive readonly rendering, duplication, clipboard transfers and conversions between paragraphs and headings.

Go and editor tests cover palette validation, persistent IDs, mark preservation and clearing a background. EN/RU checks passed, and the Linux package assembled and passed package validation. Chromium exercised applying all three styles through the floating palette.

### P01c.3 — Addressable callouts and dividers

Slash commands insert Callout and Divider. A callout wraps editable blocks and has its own persistent address. A divider inserted at a saved paragraph keeps the paragraph's identity and receives its own address on save. Both types use existing block commands, cross-page transfer and resource projection.

Schema v3 updates the block-kind column in place. The migration preserves block IDs, record foreign keys and collection embed indexing. Go validates callout children and divider shape alongside the editor schema. SQLite tests opened a v2 profile with a record bound to a block and verified referential integrity and new kinds after the upgrade. Editor tests cover insertion, identity preservation, duplication and invalid children. Workbench and Pages Svelte checks, EN/RU checks and the Linux package passed. Chromium exercised both slash commands in packaged Pages.

### P01c.4 — Task lists

The shared editor inserts Tiptap task lists from slash commands. Checkboxes persist as boolean values, and task items can nest using Tab and Shift+Tab. Lists, items and their text blocks have stable addresses. Readonly checkboxes preserve the stored state. Knowledge content includes the checkbox state with the task's text and retains citation addresses for the text block.

The frozen pnpm lockfile install, Pages Go and editor tests, EN/RU checks, Workbench Svelte checks, Workbench frontend tests (398 passed), and Linux Pages packaging passed. Chromium exercised task list insertion and toggling a checkbox in packaged Pages.

### P01c.5 — Nested column layouts

The Columns slash command inserts two editable columns and places the caret in the first. Slash commands work inside columns and callouts, including for nested column layouts. A layout and its columns have stable addresses. The renderer stacks columns in narrow panes. Both schemas validate column membership and allow two to four columns per layout. The insertion command creates a two-column layout.

Go and editor tests cover nested layouts, cursor placement, identity allocation and invalid membership. Pages Svelte checks, EN/RU checks and package assembly passed. Chromium exercised inserting a layout and then typing a slash command inside it to create a nested layout.

### P01c.6 — Toggle blocks (verification pending)

The shared editor provides addressable details blocks with a summary and nested body. Open/closed state is presentation-only. The implementation and validation tests are in dev; browser acceptance and successful CI are still required.

### P01c.8–P01c.9a — Resource attachment foundation (verification pending)

A block-level attachment wraps the existing resource reference atom. The slash command and toolbar use the host's discovered ResourcePicker; live resolution, preview and opening stay in ResourceLink. The block has its own persistent address, and existing Graph projection records a reference edge to the original resource. The editor and Go reject malformed attachment content. No binary data or arbitrary URL is stored.

Drive currently exposes both files and folders as entry resources. File-only discovery, safe image byte delivery, MIME verification and inline image rendering remain separate follow-up work. The attachment foundation must pass the editor, Go, localization, package and native interaction checks before it is considered complete.

### P01c.8–P01c.9b — Revision-pinned raster media transport (verification pending)

The optional UI-only media-read operation extends resource references. The provider and consumer must opt in via existing manifests and grants. The host checks returned identity, revision, raster MIME, byte bounds, canonical base64 and initial signature. The SDK reads bounded chunks and rejects changed identity, MIME, length or revision. Drive implements local, current-version media through its existing version store and ancestor visibility checks; it does not expose file paths, SVG, remote URLs, arbitrary file contents or older revisions. The limit is 1 MiB per image and 40 KiB per chunk.

Inline rendering, cloud files, file-only selection and browser/native acceptance remain pending. No new storage or dependencies.

### P01c.8–P01c.9c — Inline raster preview (verification pending)

Resource attachments mount the shared ResourceLink with an optional media loader. The same persistent attachment JSON and reference edge are used; no media bytes or browser URL enter the document. The shared preview loads near the viewport, limits active transfers to two, checks the current live revision, cancels obsolete loads and clears images when the target becomes unavailable. The isolated frame keeps its existing data-only image CSP. Non-image or unsupported resources retain the ordinary openable resource card. The same host-provided view works in editable and readonly mode.

This increment covers existing local Drive raster files within the transport limit. Dedicated image-only selection, cloud media, new file import, captions, sizing controls and native browser acceptance remain pending.

### P01c.8–P01c.9d.1 — Dedicated file and image pickers (verification pending)

The shared slash menu offers /image and /file alongside the general /attachment command. Providers opt into the UI-only file-search operation. Drive applies file and supported raster MIME/size filters before keyset pagination and retains ancestor visibility checks. Pages uses the existing ResourcePicker and inserts the existing addressable attachment block. No storage format changes, write permissions or direct file access are introduced. MIME metadata selects candidates; the existing media transport still verifies actual signatures before displaying bytes.

Upload, paste/drop, captions, resizing, cloud media and native acceptance remain pending.

### P01c.8–P01c.9d.2 — New file import (verification pending)

The UI-only file-import operation uses begin/write/finish/cancel with a host-scoped token. Drive reuses its staged version store, creates new local-root files only, refuses overwrites, checks raster signatures and caps pending uploads and bytes. Pages offers explicit provider and file selection with progress; it inserts the canonical receipt only if the original picker selection is still valid. No file paths or binary content enter page JSON. Initial limit: 1 MiB. A committed file remains in Drive if the page closes or its insertion point changes.

Folder destination choice, larger imports, cloud import, drag/drop, paste, resize, caption and native acceptance remain pending.

### P01c.8–P01c.9d.3 — Native file drop and clipboard (verification pending)

A shared editor capture path recognizes native File objects from clipboard and drag/drop, never URLs, HTML or Milo block clipboard formats. A single file pre-fills the existing attachment import panel; provider selection and Import and attach remain explicit. Drops resolve the target paragraph; readonly, unsupported positions, multiple files and pending pickers cannot start another import. The existing document/selection snapshot prevents stale attachment insertion. No new transport, persistence or permissions.

Initial scope: one file at a time, supported paragraph containers, current 1 MiB import limit. Desktop native clipboard and drag/drop acceptance, multiple-file batching, resize and captions remain pending.

### P01c.8–P01c.9d.4 — Attachment layout controls (verification pending)

Selected attachments expose a width slider (25–100%), left/center/right alignment and a plain-text caption (512 UTF-16 code units). Attributes are validated by the shared editor and Go backend. Each committed edit is undoable, preserves the existing block ID and reference target, and updates the node view without remounting the media loader. Clipboard copies retain layout but receive a fresh block ID. Existing attachments use 100% width, left alignment and empty caption. No CSS strings, URLs or markup enter layout attributes.

Direct pointer handles on images and native acceptance remain pending.

### P01c.10a — Local bookmark blocks (verification pending)

The shared editor provides an addressable bookmark atom with HTTP(S) URL, user-entered title and description. Slash insertion and editing preserve the original paragraph and bookmark IDs, support history and internal clipboard copying, and use text-only rendering with an explicit copy-link action. Frontend and Go validate bounded ASCII URLs with DNS-style host labels, no credentials, safe ports and percent encoding, and bounded plain-text metadata. Knowledge search and owned content project only user-entered title/description, not the URL or remote content. No network request, navigation or new permission is introduced.

Native browser opening and remote metadata retrieval require a separate authorized host contract and remain pending. No new dependencies or migration.

### Packaging limit correction

CI for fc58d0f passed Pages type checking, Go tests, 29 editor/collection tests and the Wails build, then failed because the assembled Pages HTML exceeded the 1 MiB frontend package limit (approximately 1.07 MB of JS and CSS before HTML framing). The host and package tools now enforce a matching, bounded 2 MiB HTML budget. Package total, entry count, manifest, content, RPC and file transfer limits and sandbox policy remain unchanged. Boundary and parity tests cover the corrected contract.

### P01c.10b.1 — Host-confirmed browser opening (verification pending)

The bookmark card optionally exposes Open in browser through the shared editor callback and plugin SDK. The desktop Workbench owns a global confirmation gate, checks the UI-only browser.open grant before and after consent, and calls the native browser manager. Go validates the exact URL; no automatic request, inline navigation, remote HTML or new network privilege is introduced. Frame disposal aborts pending requests. Remote metadata and native acceptance remain pending.

### P01c.10b.2a — Confirmed link metadata (verification pending)

Bookmarks offer an explicit Fetch metadata action. The existing native confirmation infrastructure mediates the new UI-only link.metadata permission. Public IPv4 HTTPS, DNS pinning, verified TLS, no redirect/proxy, bounded response and cancellation provide a deliberately narrow initial network contract. Title/description (including Open Graph text) populate a draft, never silently save or overwrite newly typed values. The dependency-free head parser is conservative; unsupported pages retain manual input. Favicon, site name, redirects, IPv6, non-UTF-8 pages, cache and native acceptance remain pending.

### P01c.10b.2b — Bounded metadata cache and site presentation (verification pending)

Metadata now includes bounded Open Graph site name. Bookmark JSON accepts optional siteName, preserving prior pages, history and block identity. The card displays site text and actual URL host using plain text only. Successful metadata is cached after confirmation, scoped to the current activation, with a ten-minute TTL and a global 64-entry bound. Query/fragment URLs, failures and cancelled requests are not cached. No persistent cache, favicon or image request, new dependencies or migration. Native acceptance remains pending.

### P01c.11a — Live Table of Contents (verification pending)

`/toc` inserts an addressable, atom-only `tableOfContents` node with a stable Block ID. It stores no headings, positions, generated HTML or navigation URLs. The shared editor outline module derives up to 128 ordered H1–H3 entries from the current ProseMirror document, including nested headings, and resolves current positions by stable IDs when a user clicks an entry. The node view refreshes on document updates and follows selection/scroll while preserving editing and clipboard identity semantics. Go and TS both reject stored snapshot data or children. Knowledge search and ranking never index the generated list, avoiding duplicate headings. EN/RU labels, tests, and packaged editor source are included.

The outline extraction is reusable for a future secondary sidebar. Native acceptance remains pending.

#### Draft heading navigation

New H1–H3 blocks are visible immediately, even before the save transaction assigns their permanent block IDs. A draft entry uses a short-lived current position guarded by its heading type, level, text and missing ID; saved entries always resolve the latest position using their permanent Block ID. No temporary identifier or position is written into document JSON.

### P01c.12a — Bounded MathML preview and Math nodes (verification pending)

The shared editor schema supports atomic `inlineMath` (in a paragraph) and addressable `blockMath` (with persistent block ID). Both store a bounded, plain-text LaTeX source (1–512 UTF-16 code units). A dependency-free safe renderer recognizes fractions, roots, scripts, Greek symbols and common operators, constructing only namespaced MathML using DOM APIs. Unsupported syntax remains visible as source text; no arbitrary HTML, URLs, scripts, CSS, macro expansion or network requests are evaluated. Go validates the same source bounds and includes raw LaTeX in owned Knowledge projections. Block math has ordinary clipboard/undo identity semantics. This is intentionally a *restricted LaTeX subset*, not full KaTeX/TeX. Full LaTeX fidelity can be added later with a pinned, licensed renderer and updated lockfile.

Inline and block editor controls, accessibility, test verification and native WebView rendering are tracked separately.

### P01c.12b — Editor controls and validation (verification pending)

`/math` and toolbar Block equation open an input and insert a block math node at the current paragraph, preserving the original paragraph's permanent ID. The toolbar's Inline formula action inserts an atomic inline node at the original text selection. Selecting either math node provides an editable LaTeX field; transactional updates support undo and preserve block IDs. Both modes are editable only while the original editor/document/selection snapshot remains current. Rendering uses the shared bounded MathML subset; unsupported syntax is shown as plain LaTeX rather than evaluated. Labels are localized EN/RU. No new package, font or network dependency was added.

### P02a.1 — Revision-aware debounced autosave (verification pending)

Pages schedules its existing staged, revision-checked save after 1.5 seconds of actual title/body changes. An untouched new page is not created by the timer. The manual Save button remains available. Autosave pauses during loading, active mutations, embedded collection drafts, invalid titles, reference selection, active editor forms, slash menus, drag gestures and composition. The timer is cancelled on component disposal or a changed snapshot. Save failures block automatic retries and preserve the draft in the current editor until explicit reload/reconciliation.

Save-time block IDs are assigned in a validated, non-history ProseMirror attribute transaction rather than by replacing editor content. This keeps the editor instance, positions and undo history intact during ordinary saves. The backend remains authoritative for revisions and block reservations. Tests exercise identity allocation, collision rejection, undo and redo.

Scope: this initial implementation uses the existing brief read-only save interval. Persistent crash recovery and conflict-copy UX are the next separate increment; no draft recovery after process termination is claimed.

### P02a.2–P02i — Page experience (verification pending)

- P02a.2: bounded SQLite recovery checkpoints use existing chunked, checksum-verified transfers, separate from saved document revisions and Knowledge. A checkpoint is committed before saving; token compare-and-swap prevents blind replacement or stale cleanup. Up to 32 checkpoints (1 MiB per body), discoverable from the sidebar after restart. Recovery starts only after the checkpoint finishes; edits made before that are not crash durable.
- P02a.3: explicit restore for matching revision, discard or copy to a new page with fresh block identities for conflicts/locked pages. Normal revision checks remain authoritative. Failed saves stop autosave; reload reconciles ambiguous replies. No automatic merge.
- P02b/c: labeled ancestor breadcrumbs and inline page title, using the existing tree and save flow.
- P02d: text/emoji icon and a Drive resource cover using the existing bounded raster preview. No remote URL fetch, separate image store or imported icon catalog.
- P02e: persistent favorite/recent shortcuts and recovery drafts, bounded sidebar lists.
- P02f/g: page options menu, page link, layout width, smaller body text and edit lock; SQL trigger prevents content changes to a locked page (including block moves). Hierarchy/metadata actions remain separate.
- P02h/i: revision-aware duplication with fresh block IDs and sibling parent, explicit move-to-page/root, nested page creation; existing sidebar drag-and-drop supports folders and pages. Duplicate shares referenced resources/collection definitions, does not recursively copy children or rewrite internal reference targets.

One migration adds page options and recovery storage. No new dependencies. Native UI acceptance and CI verification remain pending.

#### Early recovery checkpoint

In addition to the pre-commit checkpoint, a separate 600 ms idle timer persists a detached draft before the normal save, including temporarily empty/long titles. Typing remains enabled during this early checkpoint. An intervening edit schedules another checkpoint; ordinary saving waits for the current checkpoint to complete. Unchanged/reverted drafts are discarded by token, not by page ID alone. A failed checkpoint is surfaced in the editor and does not silently evict other drafts. Edits before a completed checkpoint are still not guaranteed to survive a crash.

#### Page navigation completion

The move dialog now browses both pages and folders, excludes the moving subtree, and uses the existing paginated tree revision-checked mutation. Page icons appear in the sidebar tree, favorites and recents. A chunked recovery test covers an empty title, incomplete transfer invisibility, original document isolation and stale-token reads. The migration test expects schema version 4.

### P03i — Record body knowledge revisions (partial)

Record knowledge tokens now pin the collection revision and, when materialized,
the independently versioned page body. Resolver, search content, retrieval content,
relation snapshots and approved rollup dependencies use the same token. Body-only
saves enqueue record index changes without bumping collection or record revisions.
Owned page text is included in record search and retrieval; embedded/reference
contents remain separately permissioned. Blocks remain individually addressable.

Schema migration 6 adds transactional body-update and page-attachment index triggers
and requeues existing record pages. No document data is rewritten or removed.
No dependencies or public SDK contracts changed.

Verification: Pages Go tests, Go vet, Svelte checking (zero errors; one existing
`currentResource` warning), 41 frontend/editor tests, and plugin build/package passed.
New regression coverage checks body tokens, stale search rejection, search/retrieval
body inclusion, index invalidation, unchanged collection/record revisions, restart
persistence, migration from schema 5, SQLite integrity and foreign keys.

P03 remains incomplete. P03h templates are implemented in the increment below; P03i canonical graph
and retrieval deduplication, citations/agent integration acceptance, and the full
P03j navigation/concurrency/UI audit remain pending. P03a–g existing implementation
has not received the complete acceptance audit requested for P03j. No desktop GUI
acceptance is claimed by this increment.


### P03h — Collection record templates (implemented; native acceptance pending)

Schema 7 adds `collection_templates`, a bounded collection-owned catalog of isolated
snapshots. Templates use the ordinary Pages JSON validator and shared page-body clone
engine, but are never documents, records or public block resources. Template IDs are
tombstoned on deletion. Template bodies, scalar defaults, typed schema snapshots,
outgoing relation defaults and presentation remain independent of created records.
A partial unique index enforces one default per collection. Collection deletion
retires its templates transactionally without altering already independent records.

Create/update/delete/duplicate, set/clear default, record-to-template, template-to-record
and recovery-copy operations use collection/template/record/document revision checks
as applicable. Instantiation validates current property kinds, live relations and targets;
stale defaults produce diagnostics and block creation rather than being silently
coerced or discarded. Explicit record changes override template defaults, including
Board group values. Rollups are computed by the existing engine from copied relations.

The `pavlith.document.template-editor` Workbench surface uses a strict
`template:<collectionId>:<templateId>` route and mounts the common page editor through
a scoped storage adapter. It shares slash commands, formatting, resources, attachments,
embeds, autosave, checkpointing and conflict UI. Checkpoints use `template:<templateId>`
keys in the existing recovery store, excluded from ordinary page shortcuts. Conflict
copies remain templates. A template cannot call ordinary document save, delete,
duplication or block-move operations through this adapter. Bodies and large settings
use the shared checksum-verified staged transfer, including settings beyond 8 KiB.

Standalone and embedded collections share the template picker and management panel.
The ordinary New action applies the current default; Empty record bypasses it. Explicit
template choices pin their revisions. Table, list, grid and board reuse the same creation
path; board column actions submit explicit grouping overrides. Record menus offer Save
as template only after body/property saves finish. No global Templates sidebar exists.

Limits: 32 active templates per collection; existing 1 MiB staged-transfer body/settings
limit. Native desktop acceptance is pending. No new dependencies or SDK wire contracts.
Automated verification covers lifecycle, concurrent creation, stale revisions, injected
rollback after document/block insertion, default uniqueness, references, outgoing links,
page presentation isolation, deleted defaults, large transfers, recovery isolation,
knowledge exclusion, SQLite integrity/foreign keys and persistence. Existing migration
fixtures also exercise upgrade from older profiles without losing record bodies.


### P03i/P03j — Canonical passages and verified block provenance (partial)

Materialized record projection tokens now include the `p2` projection version.
Schema 8 requeues their knowledge snapshots without rewriting user documents.
Record graph expansion contains the page's actual blocks directly, using the same
body traversal as document graphs. Owned content includes collection context and
observed record/collection revisions; multi-fragment retrieval uses a properties
fragment plus the existing ranked, bounded block-passage extractor under the
canonical Record Ref. Unapproved linked resource text is never copied.

A block fragment includes a dependency only when its block revision was explicitly
approved and still equals the body's live revision. Knowledge context deduplication
accepts these dependencies only with a verified contains edge. Context Inspector
uses the same evidence for block navigation. Existing document same-revision checks
remain intact, and unproven fragments remain separately addressable.

Record save and template instantiation are delegated through existing Agent actions,
argument confirmation and permission checks. Record save supports preserving a block
binding during scalar/title edits. No delete tools, SQL access, new Agent service or
new SDK wire schema were added. Agent template selection currently requires an
explicit template identity/revision supplied in context; templates remain unindexed.

Restored document-ID tabs now open/focus the canonical record surface and close the
old tab before mounting another body editor, forwarding a pending block anchor.
Additional tests cover concurrent idempotent materialization, composite-revision
passage deduplication, approved citation anchors, preserving bindings and salvaging
an isolated checkpoint after template deletion. Recovery copies do not revive the
deleted template or its deleted defaults.

#### P03 verification on this increment

`task ai:check BASE=8b4e7d55`, full `task linux:verify`, Pages Go tests/vet,
Pages and graph/plugins/agent race tests, 47 Pages/editor frontend tests,
Context Receipt tests, SDK checks/tests, plugin packaging and binding drift
checks passed. Svelte checks report zero warnings/errors. The initial ai:check
found a stale local-skill link to the removed task plugin; it now points to
Projects, and instruction validation plus the selected checks passed again.

A bounded `task dev:x11` smoke run with isolated XDG config/data/cache directories
built and activated development packages and reached desktop host started and
Workbench ready before being stopped with SIGINT. This verifies startup, not
manual visual/keyboard/interaction acceptance. Existing user profiles were not used.

### P03i/P03j — Canonical discovery and saved-view navigation

Schema 9 requeues body-document index entries for removal and live record entries
for projection `p3`. The migration preserves document bodies, IDs and user data.
Record body document IDs remain directly resolvable and open the canonical record
editor. Only the record and its independent addressable blocks appear in Graph
and Search discovery. Exact body addresses in Workbench Search return the Record
URI. Materialized bodies remain available as internal block-move destinations.
FTS now includes the owning collection title and supported scalar property values.
Linked content continues to use separately approved graph and retrieval operations.

Record pages opened from a saved standalone or embedded collection view carry
its identity as a Workbench anchor. The same SQL filter and order drive collection
pagination and previous/next navigation, including across page boundaries.
The collection breadcrumb reopens the saved view, Center Peek hands it off to
the editor, and the in-memory tab state keeps it when the surface remounts.
Removed or invalid views fall back to collection order. A record filtered out
by an edit has no adjacent records in that view. An unsaved view configuration
uses the default collection navigation order.

Opening a record beside an existing tab or in Center Peek focuses the existing
editor if it is already open. Newly opened Center Peek dialogs use the shared
editor and the existing dirty and saving close protection. The shared template
picker offers direct creation. Failed metadata writes preserve the in-progress
settings until the user cancels or resolves the failure.

Regression coverage includes a schema-8 database with an existing materialized
body, stale Graph and FTS candidates, exact body links, saved-view filters and
cross-page sorting, dialog handoff, same-provider context validation, concurrent
title edits, and single-editor reuse. Agent uses the existing approved workspace
search, context, open-result and action tools. Explicit template creation still
requires an observed template identity and revision. Full interactive acceptance,
including accessibility and recovery scenarios, remains separate from automated
contract coverage.

#### P03i/P03j dialog routing follow-up

Resource dialog actions now accept validated navigation anchors while
`surface.open` continues to reject anchors in canonical resource arguments.
Same-provider UI resource-open calls return an authenticated handoff route;
the existing capability declarations and permission checks still apply.
Standalone and embedded collections report navigation failures with a dedicated
English/Russian message.

`task ai:check`, `go test ./services/plugins` and `task pages:verify` passed,
including the host routing regressions and 48 Pages/editor frontend tests.
Workbench and Pages production frontend builds and documentation validation
also passed. Svelte diagnostics report zero errors and warnings. Manual Linux dialog,
saved-view navigation and accessibility acceptance remain pending.


## DS04 — Pages storage

Desktop registers the Pages schema with Data before startup. The linked Go
backend receives a private repository through the SDK. It retains the
existing action, query, search and Knowledge contracts. The isolated UI
remains installable through the plugin manager. Its `pages.v1` host
entrypoint requires the matching Desktop build.

Data owns `pages/pages.sqlite` and includes it in managed backups. Documents,
blocks, tree state, drafts, recovery, trash, templates, collection properties,
records, cells, views, links and index changes share its transaction boundary.
The Pages backend owns the schema and validation. The former publishing
worker, mirrored reads and pending queue are gone.

On first startup Data takes a WAL-aware snapshot of the previous
`plugins/data/pavlith.document/documents.sqlite`, checks its identity,
integrity, foreign keys and table counts, then publishes the imported copy.
The source stays in place. Data backs up the imported database and the
dynamic catalog before migration. Only collections identified by the old
binding and title field are eligible for retirement. Acknowledged rows must
match their native values. Pending edits use the Pages source, with the
previously published data preserved in the catalog backup. A mismatch in
acknowledged data stops startup and preserves both copies.

The catalog and native store commit separately. If startup stops between
commits, a retry skips retired bindings and completes the native upgrade.
The resulting version 14 schema has no mirror tables or publishing triggers.
The managed database is authoritative on subsequent launches. Existing
executable Pages packages require reinstalling the new package. Other
plugins retain their own storage and packaging.

Verification covered Linux host and SDK checks, the Desktop build, Pages
backend and frontend tests, and activation with the real Pages manifest.
Migration tests covered acknowledged and pending rows, conflicting mirrors,
restart and managed backup restoration. Targeted host race tests passed.
The first Linux packaging run failed on the missing executable asset name.
After correcting asset discovery, Pages packaging, package verification
and binding drift checks passed separately. Interactive profile acceptance
remains open.

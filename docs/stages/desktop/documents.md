# Documents — D01

## D01a: private persistence

The independent Go module `plugins/pages` owns `documents.sqlite` in
its future SDK activation data directory. It uses the SDK's private file
permissions, WAL, foreign-key setup and transactional migrations, and the
same pinned SQLite driver as My Tasks. No root-module dependency, host
binding, Android change or access to another plugin database is added.

The proposed owner is `pavlith.document`; a document has the canonical
resource `milo://pavlith.document/document/<id>`, with a 32-character
lowercase hex ID. Title, body, creation/update timestamps and revision are
stored together. Creation requires revision zero. Updates and deletion
require the exact current revision. A deletion keeps an identity tombstone,
removes the title/body from the active row and prevents ID reuse; it does
not promise physical erasure from journals/backups. No history, folders,
collaboration or undelete is included.

The body is the E01 version-1 JSON envelope, capped at 1 MiB. Server-side
validation bounds depth and value count, rejects duplicate object keys,
prototype-sensitive keys, nonfinite numbers and invalid node structure,
checks text-block ID syntax and uniqueness within the document, and checks
canonical resource references. Unknown extension data is preserved; this
is a structural transport validator, not a ProseMirror schema or renderer
sanitizer. Existing block IDs are retained and draft IDs may be absent.
D02 owns durable allocation, global identity and split/merge/delete policy.

Metadata-only title search uses stable keyset pagination. The prepared
Knowledge lookup exports only the title, ref and revision (or authoritative
missing); no content, relationship or model access is exposed yet.

## D01b: transport and first real consumer

The existing SDK action arguments are bounded (16 pieces of 512 bytes);
do not increase global limits or pass the full 1 MiB body as an action.
Use a bounded, owner-scoped chunk protocol with revision checks, staging
cleanup and atomic commit. Add a Linux-only installable manifest and
independent executable/frontend, English and Russian locale dictionaries,
Workbench resource editor/dirty lifecycle, title search and the declared
host-only Knowledge provider. The frontend consumes the existing Huly
editor rather than creating another rich-text engine. Complete EPL-2.0
distribution/source and browser acceptance before shipping it.

D02 projects persistent document and block identities and authorized
outgoing reference snapshots. D03 models typed collections and D04 embeds
existing View components within documents. Do not copy SiYuan AGPL code.

## D01b.1: bounded SDK transport

The backend now exposes owner-scoped SDK handlers and a Linux subprocess
entry point. Reads use a metadata header followed by 32 KiB byte chunks
encoded as base64, each checked against the selected revision. Writes
use begin/chunk/commit/cancel actions with 4 KiB decoded chunks, sequential
offsets, exact retransmission support, declared length and SHA-256. A complete
write is validated and committed with the original compare-and-swap revision.
A lost commit reply requires reload rather than blind retry. The hash checks
transfer integrity, not authorization.

Staging is memory-only, capped at four 1 MiB transfers per backend activation.
Expired drafts are pruned on transfer operations after ten minutes of
inactivity; close/deactivation clears them. There is no background worker.
Partial, failed or stale writes do not replace the live document. An
incomplete commit can continue; a complete commit attempt consumes its draft.
The existing 16 x 512 action argument and 64 KiB data reply limits are unchanged.

Search returns metadata and canonical references. The prepared SDK handlers
are not exposed until D01b.2 supplies the installable manifest and UI.
No document body is sent to search, Knowledge or AI. Added transfer tests
cover multilingual byte boundaries, retry, conflict, expiration, checksum
and lifecycle. Full CI remains pending.

## D01b.2 — installable Linux Documents surface

The standalone manifest declares a primary Documents activity/sidebar,
resource editor, title search and host-only Knowledge resolve capability.
There is no agent mutation tool or Android composition. The frontend
uses the shared navigation, toolbar, confirmation dialog and Huly
editor. A new draft is saved explicitly; the editor reports dirty/busy
state to the Workbench. A failed or ambiguous save retains the local
draft and blocks additional saves until the user explicitly reloads.
Unsupported stored schema is not silently rewritten.

The client reads revision-checked byte chunks and writes bounded base64
actions with SHA-256. It prefers Web Crypto and has a bounded local
SHA-256 fallback for opaque frames without SubtleCrypto. The fallback is
tested against Node's SHA-256 across padding and UTF-8 boundaries.
Browser/opaque-frame compatibility,
close lifecycle, real IPC transfer and conflict UX require acceptance.
The build keeps the 1 MiB HTML cap. The Documents packaging task includes
the modified Huly source and license/notice using an explicit packager
option; license review remains necessary before release.

Build with `task pages:package`, then install the resulting
`plugins/pages/dist/package` directory in the Desktop plugin manager.
The root Linux verification task now builds this package. The backend
and manifest expose only title metadata to search and Knowledge. D02
block allocation, graph projection, folders and collections are not
included. No production installation or browser acceptance is claimed.

## D02a — persistent text-block identities

The body remains the authoritative Tiptap JSON; migration 2 creates a
transactional document_blocks identity catalog. Paragraph, heading and code
blocks (including nested text blocks) acquire 32-character random lowercase
hex IDs at explicit save, with a backend fallback for older clients. The
frontend assigns them before the checked transfer so its saved snapshot
matches the stored body. An unchanged legacy body may be explicitly saved
to allocate missing IDs. Existing IDs and unknown extension data are
preserved; other structural node types are not addressable yet.

Document revision CAS, body write and identity catalog update share one
SQLite transaction. An ID is globally reserved to its original document;
a collision with another document aborts the whole write. Removing a block
or deleting a document marks the identity inactive. Explicit restoration of
the same ID in the same live document is allowed for undo; cross-document
moves and aliases are not implemented. Reordering changes the ordinal,
not the address.

On activation the resume-safe backfill indexes IDs already present in
legacy live bodies, one document per transaction. It does not change their
body, timestamp or revision and does not invent IDs for missing blocks.
Conflicting legacy IDs fail activation rather than silently reassigning
identity. A large legacy workspace can take time to backfill; no background
worker is added. Rebuild the updated plugin before opening the migrated
database; older builds cannot open schema 2.

Knowledge resolve now accepts document and block resource types. A block
uses `milo://pavlith.document/block/<id>`; metadata contains only the
document title, kind/ordinal and owning document revision, not block text.
Removed identities return authoritative missing. No block content, AI
tool, outgoing snapshot or auto-indexing is exposed yet. D02b will add
explicit resource-reference relations, block navigation and validation of
split/merge, paste and undo behavior. Tables and collections need separate
identity policies.

Added tests for allocation, nested blocks, rollback on collisions, removed
identities, same-document restore, persistence, migration and projection
privacy. The transfer roundtrip fixture includes an explicit block ID:
allocation of a missing ID is a deliberate save-time normalization.

## D02b.1 — outgoing relations and local block navigation

The host-only provider now implements the existing complete relations
snapshot contract. A document contains its identified text blocks; explicit
resourceReference atoms belong to the nearest identified text block, or to
the document if there is no such ID (including legacy bodies). Only canonical
addresses are projected, with duplicate edges collapsed and self-edges
omitted. Text, labels, marks and arbitrary extension attributes are not
projected. The host still authorizes and resolves each target live.

The provider reads the current committed body and, for block requests, its
active identity in a single SQL query. No additional persistence or schema
migration is introduced; stale/failed saves cannot publish draft changes.
Deleted sources are unavailable, not empty snapshots. Empty live snapshots
remove previous edges when refreshed. The existing limit of 64 distinct
outgoing edges per source is retained: oversized snapshots fail explicitly,
never truncate and replace the old cache. Large document traversal and
paged/revision-bound snapshots remain follow-up work.

Knowledge Inspector can traverse the published edges and verify backlinks
using the existing host UI. Exact block URI discovery returns the canonical
owning document's open action; the editor offers a local jump by block ID or
URI, focusing the matching text block without editing it. This avoids
duplicate editable tabs for one document. Automatic cross-document deep
links, clickable reference atoms, block address copying, and browser
acceptance of split/merge/paste/undo remain follow-up work. Index refresh is
explicit and backlinks are not globally exhaustive.

Tests cover nested blocks, duplicate and self references, privacy, stale
writes, deletion, restoration, restart, legacy fallback and snapshot limits.
Go and browser/CI execution must still be verified.

## D02b.2a — interactive references and a bounded resource picker

The shared editor accepts an optional host-owned reference activation
callback. Ctrl/Cmd-click (or Ctrl/Cmd-Enter on a selected atom) requests
activation; the toolbar provides an explicit keyboard-accessible action.
Ordinary clicks still select atoms for editing. No URI becomes an href,
network request or arbitrary action. The editor can report the ID of the
selected text block; Documents exposes a selectable canonical address for
a block present in the last saved snapshot, including in opaque frames
where clipboard permission may be absent.

Documents offers a bounded explicit picker for documents, tasks, contacts,
mail and Drive. It queries only the selected source. Tasks now provide
a read-only tasks.references capability analogous to the existing providers;
the manifest declares the specific search/open operations. All external
opens use the authorized integration contract and a fixed provider action.
The host-only Knowledge provider is not called by plugin frames. Unknown
reference types remain inert/unavailable, not executable.

A block-location query reads live metadata within Documents' own store.
Same-document references reveal the identified block. Cross-document block
references open the canonical owning document and expose the address in the
source editor for manual reveal; automatic cross-tab anchor delivery is
still a follow-up, as are direct block search in the picker and browser
acceptance. No draft is implicitly saved or overwritten.

## D02b.2b — transient cross-tab anchors

Resource editor actions accept an optional bounded presentation anchor.
The native surface-open request still receives only the canonical resource
ID, and native action authorization explicitly checks the bounded anchor only
for a declared resource editor action (never a dialog or singleton). The Workbench
reuses its existing resource editor, then publishes an ephemeral anchor
scoped to that tab's editor context, not the persisted workspace. The
private frame channel replays a pending anchor after connection and accepts
an acknowledgement only for its own tab and matching request. A newer
request supersedes the older one.

Documents resolves a block in its own store before opening its owner with
the block ID as anchor. The target waits for editor readiness and any
ongoing save, then focuses the block in its current draft without saving
or discarding it. Exact block-address search includes the anchor; the
reference picker also accepts a block ID or canonical address. If the
current draft no longer contains it, navigation reports missing rather
than reloading. Existing separately opened new: draft routes are not
canonicalized by this change. Added headless ProseMirror split/join/history and attribute-policy tests,
including save-time allocation for a copied draft without HTML identity.
These are not browser tests of the Tiptap command and clipboard pipeline;
real split/merge/paste/undo and cross-tab focus acceptance remain required.

## D02b.3a — revision-pinned relation pages

Documents now declares the host-only relations-page operation instead of
the legacy single snapshot operation. Each page contains at most 64 distinct
edges and is pinned to the source revision obtained through resolve.
The Knowledge Service collects at most 1,024 edges, rejects inconsistent
revisions, duplicate edges, malformed offsets and truncated snapshots, and
rechecks the source revision before replacing projected edges. Backlink
verification uses the same complete reader. Legacy providers retain their
64-edge limit. The limit is a safety bound, not an unlimited graph API.
No schema migration is necessary; pages are never persisted separately.

Resolution of every target remains live and authorized; time budgets and
the cross-store consistency caveat still apply. The Inspector continues
to render the complete bounded result, not a virtualized graph. Large
snapshots currently reparse the committed body per page. Browser acceptance
and new: draft-route canonicalization remain follow-up tasks.

## D02b.3b — canonical document tabs

After an acknowledged first save (or a successful reload of an already
saved new: route), Documents asks the host to promote the current tab to
the same committed ID. This is a presentation-only operation scoped to the
authenticated editor frame. The manager rejects foreign/stale identities,
different IDs, native session-bound editors, and collisions in any group.
It preserves tab ID, context, pin, title, dirty protection and layout; the
frame's bound resource changes for subsequent requests. Resource navigation
then reuses the canonical tab. A failed promotion is reported separately
from a durable save and can be retried without saving again. No other tab
is implicitly closed. Existing resource restoration policy is unchanged.
Tests exercise promotion, stale binding rejection, persistence shape and
dirty collision behavior. End-to-end desktop/browser acceptance is pending.

## D03a — collection storage and property definitions

Collections live in Documents' private SQLite store as independent resources,
not Tiptap tables or copies of a document. Migration 3 adds collections
and collection_properties without rewriting documents or their block IDs.
Collection and property IDs are stable 32-character lowercase hexadecimal
identities; deleted IDs are reserved by tombstones. Collection revision
is a CAS token for title and every schema mutation. Property definitions
are ordered and bounded to 32 live properties; names are unique within a
collection (case-insensitive), rename preserves identity, and kind cannot
change without a future explicit migration. Initial property kinds are
text, number, checkbox, date and reference. No cell values are stored yet.

Owned data/action operations expose metadata pagination, a consistent
schema read, create/rename/delete collection, and add/rename/delete
property. A typed frontend client uses the existing owned transport.
Collection resources have the canonical address
milo://pavlith.document/collection/<id> and are discoverable through their
own metadata-only search provider and the host-only Knowledge resolver.
The collection relation snapshot is empty until records exist. No editor
open action is advertised for a collection yet. The deletion transaction
must be extended when record/cell storage lands.

D03b defines validated cell value contracts; D03c adds stable records and
block bindings; D03d renders the collection using the existing
@milo-platform/view table and property presentation components. Multiple
embedded views will reference one collection ID, not duplicate its data.
No UI, filtering, rollups or embedded collection node is delivered here.

## D03b — typed scalar cells

The cell contract is a JSON scalar whose type is determined by the live
property definition. Text is preserved (2,048 UTF-8 bytes, newline and tab
allowed, other controls and unpaired surrogates rejected). Number means a
finite IEEE-754 value with magnitude at most 2^53-1, not exact decimal
accounting; negative zero normalizes to zero. Checkbox is a JSON boolean.
Date is a real Gregorian calendar day from 0001-01-01 through 9999-12-31,
without timezone or timestamp. Reference is a canonical Milo URI, not a
label, executable action or authorization. All kinds allow explicit null
to clear a value; omitted properties remain unchanged. No type coercion
or implicit conversion occurs.

A sparse patch identifies each property by ID. Both Go and TypeScript
reject unknown or duplicate IDs and invalid values as a whole; the Go
normalizer is authoritative. The next storage increment must load live
schema and validate inside the same revision-checked write transaction.
Raw scalar JSON is bounded at 8 KiB on the backend, independent of the
transport's own payload limits. Bulk record transfer is not added here.
Shared test fixtures exercise both runtimes. This stage does not persist
records, cells or graph edges and does not resolve references live.

## D03c — records, sparse cells and block bindings

Migration 4 adds collection_records and collection_cells. Records have
stable IDs, independent titles and revisions, plus an optional persisted
local block ID. One block can bind to at most one live row per collection,
but may belong to multiple collections. A binding is not a copy or a
live text mirror. New bindings require a live block; deletion of a block
leaves the record intact and the binding unresolved until restored or
explicitly changed. Collection/record deletion tombstones IDs, clears
bindings and deletes cells. Property deletion removes its cells atomically.

Every record write checks the collection and record revision, validates
against active properties in the same transaction and bumps both revisions.
Null clears a cell, omitted properties are untouched. Composite foreign
keys prevent cross-collection cells. Record lists are metadata-only, 24
per page, and cell reads are separate pages of four values pinned to the
collection revision. The existing action payload bound remains in force;
large multi-cell updates need multiple explicitly acknowledged edits.
Collections allow up to 1,024 live records to fit the complete Knowledge
snapshot bound.

Collection and record Knowledge relations are derived from committed rows:
collection contains record, record bound-to block, record references
canonical cell targets. Record projection revision uses collection revision
to invalidate schema-dependent edges. Missing targets are resolved by the
host, not by reading foreign stores. No auto-refresh or global backlinks
completeness is implied. Collection editor UI and record search/open
actions are deferred to D03d; the typed client exposes owned operations.

## Verification

D01a adds store, persistence, stale revision, tombstone, pagination,
projection and JSON boundary tests. The root verification task includes
the independent Documents backend. Go and Linux CI execution are pending.
This increment is a backend foundation, not an installed or usable
Documents plugin.

## D03d — standalone collection table

The Documents sidebar now lists collections with independent title search and
pagination, and the create menu opens a dedicated collection resource editor.
Collection search results open the same editor. The table reuses
`@milo-platform/view/table` with dynamic property columns; no second table
framework or schema migration is introduced.

The editor supports collection creation/rename/delete, record creation/rename/
delete, optional block ID or canonical block URI binding, and opening a bound
block in its owning document. Properties can be created, renamed and deleted;
their existing kinds are immutable. Text, number, checkbox, date and canonical
reference cells use explicit edits, including clearing values without confusing
false, zero or empty text with missing data. Destructive edits require a
separate confirmation. The Workbench dirty indicator tracks the active draft.

Each page reads the record list and all sparse cell pages against the same
collection revision. The editor serializes writes, refreshes the first page
after success, and retains the draft and blocks writes after an uncertain or
conflicting response until an explicit reload. No optimistic overwrite or
automatic retry is used. Reads are abortable on unmount. Full snapshot loading
is intentionally avoided; at most one record page is displayed.

Reference input accepts canonical URIs; richer resource pickers, persisted
views, filtering/sorting/grouping, rollups, embedded collection nodes and
automatic block-title synchronization are follow-up stages. Browser/IPC,
Svelte build, packaging and end-to-end acceptance still require verification.

## D03e.1 — revision-bound collection view queries

The new record-view endpoint applies a typed filter, up to three ordered
sort keys and an optional grouping key to the entire live collection in
SQLite before fetching a bounded 24-row page. All field IDs are resolved
against the live schema in the same read transaction; SQL expressions and
operators are generated from an allowlist and values are bound parameters.
Null is distinct from false, zero and empty text. Null sorts last in either
direction; group order is ascending, with missing values last. Comparisons
and substring matching are case-sensitive. Numeric/date inequalities are
supported; equality is typed. The title field is synthetic and cannot be null.

Pagination uses a bounded offset with a digest of collection ID, revision
and query specification, rejecting reuse with another view or revision.
The existing cell-page protocol remains unchanged. The editor offers one
filter, two sort keys and grouping through explicit Apply/Reset controls,
using the shared table and grouping helper. A group can span pages and is
labeled as such. Property deletion resets an affected view rather than
silently reinterpreting it.

This stage does not persist named views, change column order/visibility,
or add board/list/grid layouts. Those are D03e.2 and later. No migration
or dependencies are added. Go tests and frontend acceptance must run in CI.

## D03e.2 — persistent named views

Migration 5 adds collection_views, independent of record and cell storage.
Each saved view has an immutable ID, collection ownership, unique live
case-insensitive name, revision, timestamps and versioned configuration.
The configuration holds the existing typed query, property column order,
and hidden property IDs; the title column is always first and visible.
New properties not listed in a view append in schema order. Up to 24 active
views per collection are allowed. List returns metadata only; get reads
one config and reports whether it still matches the live schema.

View save/delete uses collection and view revision CAS in one transaction.
Deletion retains a tombstone; collection deletion clears view data in the
same transaction as records and cells. Deleted properties invalidate saved
views without changing their stored query or silently widening their results.
The editor offers explicit repair or delete; a broken view displays no rows.
Changes to the active settings are temporary until Save or Save as new.
No new graph resource type is created; views do not duplicate records or edges.

The editor supports switching, naming, updating, deleting views and adjusting
three sort keys, grouping and column visibility/order. The default all-records
view is implicit, not a stored row. The selected view is not persisted as
a startup preference. Board/List/Grid and compound filters remain follow-up.
CI, isolated-frame build and restart acceptance must still be confirmed.

## D03e.3 — universal collection layouts

Version-1 view configuration accepts an optional layout (table, board, list,
grid). Existing configurations without the field read as table; saves
normalize the default, with no additional SQLite migration. Invalid layout
names are rejected by the backend.

The editor reuses the shared DataTable, Board, ListView/ListItem and
GridView/GridTile. All render the same revision-bound query page and the
same visible, ordered properties. Title, cell edits, deletion and bound
block navigation use the same draft workflow across layouts. Board buckets
use typed values, preserving false, zero, empty text and missing as distinct
keys. Without grouping, a board has one column; checkbox grouping always
shows false, true and missing columns. Other columns are discovered from the
current page. Counts are page-local, not global. Grouped list/grid/table
retain page boundaries. Drag/drop and manual card ordering are deliberately
not enabled; moving a card requires an explicit edit of the grouped property.
No record, cell or graph relation is duplicated. CI/browser acceptance
remains required.

## D03f.1 — directed collection relations

Migration 6 adds collection_relations (typed relation definitions with
stable IDs, source/target collection, immutable cardinality one/many and
revision) and collection_record_links (normalized link sets with composite
foreign keys to both record owners and the relation definition). Scalar
reference properties are unchanged. Relations occupy a separate schema
namespace for now, not a scalar property kind.

A collection can define up to 16 live relations, each record can link to
up to 32 targets per many relation or one per one relation. Same-collection
relations are permitted; a record cannot link to itself. These are directed
relations, not automatic reciprocal fields or global one-to-one uniqueness.
Names are unique within the relation namespace. Rename retains identity;
target/cardinality changes require a new definition.

Owner-scoped SDK operations list/save/delete relation definitions and
read/replace the full link set of a single record/relation. Writes compare
collection and (as applicable) relation or record revision, validate all
live target records in the declared collection, reject duplicates and
foreign IDs, and commit atomically. An empty array clears links.
No target title is copied. Read results are bounded ID sets.

Deleting a relation removes its links and retains a tombstone. Deleting a
record removes outgoing and incoming links, advancing affected live source
record and collection revisions in the same transaction. Deleting a
collection also retires incoming/outgoing definitions and clears their
links, bumping affected external source revisions. No cascading record
deletion is performed. Target rename does not affect link identity.

The frontend transport is prepared; relation editor/picker, reverse
navigation, graph projection, view integration and rollups are not yet
implemented. Tests cover migration, lifecycle, CAS and deletion semantics;
CI execution is required.

## Shared resource references (LC08c.2)

The document, block, collection and record resource types are registered on
milo.resource.references v1. Search returns at most 24 live id/name pairs;
blocks are exact-ID/URI only. A record link opens the owning collection and
delivers an ephemeral record anchor. The editor loads that exact row and its
cells against the current collection revision, independently of saved-view
filters and pagination. Existing drafts and the active view are preserved.
The Documents picker shares the same owner-local search implementation;
My Tasks can now select these types. No new schema or dependency.

## D03f.2 — relation editing and graph projection

Definitions and linked record sets can be edited in the collection editor.
The owner-scoped relation-counts query returns sparse page-local counts
under the same source revision, without fetching potentially large title
sets per cell. Relation columns appear after scalar properties in all
four layouts. Picker searches are bounded pages; selected targets are
retained across searches and pages. Save still validates the full set in
one transaction. Exact record navigation reuses the canonical record reference and existing
collection editor anchor, independent of saved-view filters or page position.

The Knowledge provider projects one directed edge per definition and
target using the stable predicate relation-<definition-id>; rename
does not change edge identity. No duplicate graph storage is introduced.
Reverse record lookup uses authoritative links with live keyset pages
and source collection/title metadata. It is not a revision-pinned multi-page
snapshot; refresh re-reads current data. No automatic reciprocal relation
definition is created. Relation sorting/filtering/grouping, per-view
relation column configuration and rollups remain follow-up.

## D03f.3 — read-time rollups

Migration 7 persists only rollup definitions (stable ID, revision,
relation, target scalar property, operation), not derived cells.
Each collection allows up to 16 definitions. COUNT counts linked
records; SUM/AVG/MIN/MAX accept numeric properties; COUNT_TRUE and
PERCENT_TRUE accept checkbox properties; COUNT_UNIQUE counts distinct
non-null typed values of a scalar property. SUM and counts return zero
for empty sets; AVG/MIN/MAX and PERCENT_TRUE return null when their
denominator/input set is empty. PERCENT_TRUE uses all linked records,
including unset checkboxes, as its denominator and returns 0–100.
Numeric aggregations use SQLite floating-point semantics, not decimal
financial arithmetic.

Definitions are edited using source collection and definition CAS.
Deleted relation/target property dependencies are retained as invalid
definitions; no misleading zero is returned. Explicit edit repairs
them. Collection deletion tombstones its own definitions. Rollups
cannot target another rollup, eliminating recursive evaluation.

rollup-read accepts up to one page of record IDs and returns definitions
and numeric/null values calculated in a single read transaction against
live target data. The result is a read-time snapshot; target edits do
not bump source collection revision, and pages are not a globally
revision-pinned computed snapshot. Reload recalculates; no persistent
cache or live cross-window invalidation is added. Rollups render as
read-only columns/cards in all layouts and the linked-record panel.
Sorting/filtering/grouping and saved visibility/order of derived columns
are deferred.


## LC13 — release schema and shared pickers

New SQLite profiles start at the complete schema version 1. Incompatible
pre-release schemas and incomplete block projections cause explicit open
errors. Saves maintain block IDs, tombstones, collection embeds and their
index feed within the write transaction. Saved collection views require an
explicit table, board, list or grid layout. A stored view with a missing layout
is treated as invalid until the user saves a valid configuration.

Collection embeds and record relations use the shared resource picker.
Documents owns collection and record filtering, selection cardinality,
revision-bound record cursors and the final embed revision check.
[Release consolidation](lc13.md)

## Pages: hierarchical navigation and plugin naming

The plugin is presented as Pages (Страницы), with source under `plugins/pages`, a `pages` executable and `pages:verify` / `pages:package` tasks. Existing canonical owner/type identities and SQLite storage paths remain unchanged to preserve saved resource references. The Primary Sidebar uses the shared tree components with nested pages and folders. Deleting a parent page promotes its children; deleting a nonempty folder is rejected. Native acceptance remains pending.

The Workbench header provides the Pages title, refresh control and Create menu. The sidebar body shows the page and folder tree. Create a root folder from the header menu, and find existing pages and collections through Command Center search. Pages verification and packaging, all 384 frontend tests and localization validation passed. A GTK4/WebKit fixture with mock data verified the tree-only sidebar, nested page selection and root folder creation followed by tree refresh.

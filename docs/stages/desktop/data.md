# DS01 — Data Service Foundation

Milo introduces a host-owned, local-first data catalog in `services/data`.
It reuses the existing SQLite driver and the SDK's private WAL storage and
migration helper. No external server or new dependency is required.

- Native hosts register the service through `services/system` when a data
  directory is available. The file is `<data>/data/data.sqlite`.
- Stable IDs, owner-scoped collection names, revision and timestamps are
  persisted. Collection discovery is bounded and owner-scoped.
- This is a trusted Go API only. No plugin RPC, arbitrary SQL, or direct
  agent access is exposed. The owner is a host-supplied identity.
- Existing plugin databases and graph resource projections are unchanged.

Next: DS01.02 defines the dynamic schema registry and typed field metadata;
DS01.03 introduces transactional SQLite DDL. Keep one canonical record identity
when integrating Pages. Temphia DynDB is an architectural reference;
this stage uses Milo's existing infrastructure and contains no copied
Temphia source.

Verification: `go test ./services/data ./services/system`; desktop host
lifecycle: `go test ./desktop` in the supported native build environment.

## DS01.02 — Dynamic Schema Registry

Schema version 2 adds owner-scoped groups, optional collection group membership
and ordered, stable field identities. The trusted Go API exposes CreateGroup,
ListGroups, GetSchema and ReplaceSchema. ReplaceSchema is an atomic
compare-and-swap on the collection revision, including group membership and
field metadata. Cross-owner group references are rejected in the API and by
composite foreign keys. Collection names remain unique per owner.

Initial field kinds match Pages (text, number, checkbox, date, reference).
Field values and physical record tables do not exist yet. DS01.03 must couple
DDL and metadata changes in one transaction; DS01.04 expands field validation.
No plugin or agent endpoint is exposed.

## DS01.03 — SQLite Dynamic DDL Engine

Schema version 3 adds the physical table registry. Existing DS01/DS01.02 catalogs
are materialized transactionally before the service becomes available.
New collections create their physical table in the catalog transaction.
Tables and fields use validated stable IDs (records_<id>, f_<id>) rather
than user-entered names. Physical tables are STRICT and contain record
identity, revision and timestamps. Schema changes preserve values for
unchanged field IDs and kinds. Removing populated fields, converting
populated field types or introducing required values without a backfill
is rejected. Renames/reordering are metadata-only.
Structural changes rebuild the table atomically; future DS01.07 indexes and
FTS must be reconciled in the same transaction. No arbitrary SQL, record
RPC or plugin access is exposed. DS01.04 adds typed value validation.

## DS01.04 — Typed Fields Registry

Version 4 expands field kinds and persists select options. A single registry
maps field kinds to SQLite storage. EncodeValue and DecodeValue validate JSON
values without permissive coercion. Dates are YYYY-MM-DD; timestamps normalize
to fixed-width UTC RFC3339; currency uses signed integer minor units within
the JavaScript safe integer range (currency code is application metadata).
Location is [longitude, latitude]. References and file fields accept canonical
Milo resource URIs; existence, file kind and authorization are not checked yet.
Select options are strings; removing an option in use is rejected. Formula,
rollup and record CRUD remain future stages. No frontend or RPC is exposed.

## DS01.05 — Record CRUD and Batch Operations

Trusted Go callers can create, get, patch, delete and page through records.
MutateRecords provides mixed atomic batches for one collection, at most 100
distinct IDs. Writes check the schema revision and update/delete check the
record revision. Values are keyed by stable field ID; omitted patch fields
remain unchanged, explicit null clears optional values. Unknown fields and
missing required values are rejected. SQL values are bound parameters.
Individual records are bounded to 1 MiB of field IDs and JSON values and
batches to 4 MiB (input and returned values separately). Lists are ID-ordered
keyset pages with a value-byte budget. IDs are caller-provided stable hex
identifiers; callers must not reuse deleted IDs (durable tombstones are not
implemented yet). No schema migration, frontend or plugin RPC is introduced.
References remain syntax-checked only until authorized resolution is added.

## DS01.06 — Query Engine

QueryRecords supports bounded nested boolean filters, typed comparisons,
literal case-sensitive text matching, array membership, null predicates,
field projection, up to four sort fields and optional exact count.
All identifiers derive from catalog fields; all input values are bound.
Pagination uses the last record ID as a live anchor and the record ID as a
tie breaker. A deleted anchor is rejected; concurrent changes to sort values
can change page membership. Query schema revision must match. No raw SQL,
cross-collection joins or FTS are exposed by this stage.

## DS01.07 — Indexes and FTS5

Schema version 5 persists index specifications. ReplaceIndexes atomically
replaces normal/unique composite indexes and at most one FTS5 index per
collection. Indexes use field IDs, not user labels. FTS5 uses Unicode token
search and insert/update/delete triggers; table rebuilds restore indexes
and rebuild FTS from committed record values. Schema edits that invalidate
an index are rejected until the index is explicitly changed. QueryRecords
accepts Text as a literal FTS phrase (not raw MATCH syntax). Unique indexes
have native SQLite NULL semantics. Index changes increment schema revision.

## DS01.08 — Transactions and Revision Control

Version 6 adds durable record identity tombstones. A deleted ID cannot be
recreated in the same collection. MutateCollections provides bounded atomic
multi-collection writes for one trusted owner, with 16 collection and 100
operation limits and a shared 4 MiB value budget. All collection revisions
are validated in the transaction before writes. Existing MutateRecords is
a wrapper over the same implementation. Tombstones cover deletions from
this version onward; previously deleted IDs are not recoverable.

## DS01.09 — Relations and Reverse References

Version 7 adds a transactional derived reference index for reference, file
and multifile values. Native records have canonical milo://milo.data/record/
addresses with collection ID and record ID separated by a colon. Internal
targets must exist and belong to the same owner. Batches validate the
final state, allowing forward references and unlink+delete in one commit.
Deletion of a still-referenced internal target is rejected. External
references are syntax-only until provider authorization and resolution are
wired; the backlink API is owner-scoped and trusted-only. Existing links
are backfilled without destructive repair. Relation pages use bounded
offset pagination, not a stable snapshot across concurrent writes.

## DS01.10 — Computed Values (initial engine)

Version 8 stores nonrecursive computed definitions, evaluated in a live
transaction. Binary numeric formulas support add/subtract/multiply/divide.
Rollups aggregate incoming reference links from an owner-authorized source
collection: count, sum, avg, min, max, count_true, percent_true, count_unique.
Missing dependencies remain visible as invalid, consistent with Pages.
No arbitrary scripts, persisted computed cells, currency arithmetic,
computed sorting/filtering or direct Pages migration yet. Computed values
have a separate read API rather than writable physical field columns.

## DS01.11 — Change Events and Activity History (durable feed)

Version 9 adds an append-only owner-scoped metadata feed. Collection creation,
schema/index/computed updates and record create/update/delete append events
in the same transaction. Record batch events share one transaction ID;
rollback leaves no event. ListChanges supports collection/record filters
and sequence pagination. Deletion events carry the last live revision.
Values are intentionally not logged. Prior changes are not reconstructed;
live notifications, retention policy, user attribution, before/after
diffs and automation dispatch remain future work.

## DS01.12 — Saved Views

Version 10 persists ordered, named views with stable IDs. Table, list, gallery,
board (select grouping), and calendar (date/datetime field) are presentation
metadata; rendering is a later frontend stage. Views store typed filters,
sorts, projections, literal FTS search and count preferences. ReplaceViews
is revision-checked and journals the change. QueryView uses QueryRecords,
rejecting a stale revision. Invalid dependencies are retained and explicitly
marked invalid on list rather than silently deleting a user's view.

## DS01.13 — Go Data SDK and Plugin Host

Shared Go wire types live in sdk/go/data and are aliased by the host store.
The new data.store.read and data.store.write grants are separate from
the existing plugin backend data.query method. Plugin Host derives the
owner from the active session and checks operation class, request limits
and strict JSON decoding. Existing plugin data directories are unchanged.
Writes return compact receipts (no full record copies). RPC requests are
limited to 16 KiB and responses to 64 KiB; large reads must reduce page
size or use field projection. No arbitrary SQL, cross-owner access, or
agent access is exposed. External references still require provider
resolution in later stages.

The TypeScript contract is exported from @milo-platform/plugin-ui/data.
connect() exposes dataStore with the same operation classes, through the
existing MessagePort and session-checked Workbench transport. The frame
allowlist includes only the two new data store methods, not arbitrary
service calls.

## DS00 — Stabilization in progress

The initial DS01–DS01.13 implementation has been formatted with `gofmt`.
Verified locally: Data Service, Plugin Host, System and Go Data SDK tests.
Mail's inline-image occurrence counter had been declared in the attribute
sanitizer instead of the traversal; that build blocker is fixed separately.

The query compiler now supports bounded typed `between`, `in`, `notIn`,
`notContains`, `hasAny` and `hasAll`, with parameter binding and regression
coverage for zero, null, literal wildcard characters and SQL-like input.

Catalog version 11 adds archive metadata and permanent collection tombstones.
Trusted callers can rename/delete empty groups, rename/archive/restore
collections, inspect dependency counts and explicitly confirm deletion of
populated collections. Incoming references and computed dependents prevent
deletion. Physical tables, FTS triggers, indexes and catalog metadata are
removed atomically, while activity and deleted identity remain durable.
These APIs do not yet constitute DS01.15/DS01.16 UI completion. Safe field
conversion/backfill, full expressions, attribution and live notifications
remain part of stabilization.

## Shared contracts and trusted Workbench

TypeScript Data and Resource contracts now live in the independent
`@milo-platform/data-contract` package. SDK entrypoints re-export the same
implementation, avoiding a View/Plugin SDK dependency cycle. The operation
router is shared by session-authorized Plugin Host RPC and a native Workbench
adapter. The native adapter always uses `milo.user`; plugin sessions retain
their manifest owner. Neither transport accepts an owner argument. Native
requests/replies are bounded; plugin limits remain unchanged.

Schema version 12 persists field configuration: stable select option IDs and
separate labels, currency code/precision, allowed reference owners/types,
and validated insert defaults. Label changes preserve record/filter values.
Existing populated values are checked when constraints change; changing the
currency/precision of populated money is rejected. Currency storage remains
integer minor units. No external reference existence check is claimed.

## DS01.14 — Shared fields (implemented for physical registry; verification ongoing)

`@milo-platform/view/data` exports the canonical field presentation registry,
validation, formatting, FieldEditor, FieldValue and RecordForm. It covers the
17 physical backend kinds. Resource Picker/Link integration is injected by
consumers; View has no native binding or plugin dependency. Null, zero, false
and empty strings remain distinct. RecordForm supports validation, JSON parse
errors, dirty drafts, asynchronous failure and submit state. Computed formula
and rollup values are currently read-only in the record inspector.

## DS01.15 / DS01.16 — Initial schema designer and Data Workbench

The desktop shell registers a Data activity, catalog sidebar, collection editor,
actions, context menus and a collection search provider. The catalog supports
creation, rename/move, archive/restore and dependency-checked deletion. The
shared schema designer supports field ordering, type/required/options/default
configuration and a change review before applying the existing safe schema API.
Advanced configuration and filters currently use JSON controls.

The shared DataExplorer uses the native Query Engine, DataTable, ColumnManager,
List, Grid and Board. It supports bounded paging, sort, filter/FTS, record forms,
inline edits, row selection and confirmed batch deletion. Saved presentations
use `data_views`. Calendar currently renders a date-ordered agenda for the
current page. Index and computed definitions, record activity, relations and
backlinks are accessible in the editor. Workbench sessions retain drafts and
participate in the existing dirty-close lifecycle.

These are partial DS01.15/DS01.16 implementations: visual migration/backfill,
full calendar grid, table clipboard/navigation/resizing, global storage settings,
favorites/recent and provider browsing remain outstanding. Pages has not been
migrated, so DS01.17–DS21 are not complete.

Verification in this block: `go test ./services/data ./services/plugins
./services/system ./desktop`, Go Data SDK tests, `task sdk:check`, resource
contract frontend tests, `task frontend:check`, `task i18n:check`.

### Explicit schema migrations

`schema.migrate` is shared by native, Go SDK and TypeScript SDK callers.
A preview uses the read operation class and always rolls back; apply requires
the write class. Both validate schema and owner in the transaction. Per-field
conversion and populated-column deletion require explicit field ID lists;
backfill values are typed and keyed by stable field ID. Conversions are narrow
and deterministic (text/number/integer minor units/boolean), not scripts.
Currency code/scale changes require a separate money migration and are rejected.

The engine streams one record at a time into a replacement STRICT table,
validates/rebuilds indexes and FTS, rebuilds references, and commits schema and
activity atomically. Record revisions advance when values change. Failed DDL,
conversion, required values or unique constraints leave original data intact.
Previews include record/dependency counts and at most twenty incompatibility
samples without leaking field contents. Applying always revalidates the live
revision. The Schema Designer displays the preview and an explicit confirmation.
Long-running migration Task Service/progress integration is still outstanding.

Verified: explicit migration regression test, full Data/Plugin Host/desktop
unit packages; frontend and SDK checks rerun for the new contract.

### Durable feed lifecycle

Version 13 adds actor identity (host user or activated plugin), durable named
consumer cursors and an explicit retention floor. Acknowledgements are monotonic;
retention respects the slowest registered consumer. A reader older than the
retention floor receives `resetRequired` and must rebuild its projection.
Records and tombstones are never pruned with activity. Existing activity has
unknown actor rather than invented historical attribution.

Data mutations invalidate the existing typed, window-scoped Wails event queue
only after commit. Failed batches and rolled-back migration previews do not
notify. The Data sidebar/editor subscribe through their contribution lifecycle;
read snapshots and durable cursors remain authoritative. No independent global
event bus has been introduced. Retention/cursor APIs are currently trusted Go
operations; the full policy editor and external automation adapter remain future
work. Group mutations now journal events too.

### DS01.10 expression engine and extended fields

Computed formulas now use a bounded, typed JSON expression AST. Supported
operations include arithmetic, comparisons, boolean operations, lazy `if`,
`coalesce`, null tests, string operations and deterministic UTC date operations.
Field references can target other computed definitions. Dependency validation
rejects missing inputs and cycles before commit; later missing dependencies
remain visible as invalid values. Evaluation has no SQL, JavaScript, loops or
ambient clock. Expression depth/nodes, arguments, strings and output are bounded.
Money fields cannot enter floating-point formulas.

Version 14 converts existing binary numeric definitions to the expression AST;
the obsolete binary runtime/SDK fields are removed. Computed results now carry
JSON values, including strings/booleans/null. Version 15 adds integer, duration
(integer milliseconds), HTTP(S) URL and multi-reference fields to the single
registry/DDL/validation/filter/relations/UI path. Decimal arithmetic is deferred
rather than falsely advertising exact decimal operations over binary floats.
Rollups support incoming and outgoing single/multiple native record references,
using the existing Pages-compatible aggregate names and owner validation.
Computed filter/sort pushdown and provider rollups are still outstanding.

Verified: null/zero/false semantics, computed dependencies and cycle rejection,
multiple outgoing references, live rollup results and restricted deletion.

## DS01.18 — Provider registry (read/search integration)

The native Data Service owns activation-scoped provider leases. Existing
`milo.resource.references` capability declarations are adapted rather than
adding a competing manifest discovery mechanism. Contacts, Mail, Project,
Pages and Drive automatically expose their declared resource types when active.
There is no Calendar plugin in this checkout. Metadata search and live get use
the owning plugin's handlers; domain databases and credentials stay in place.
Results retain canonical resource references. The shared Resource Picker and
Resource Link are connected to the Data editor and provider browser.

Provider discovery/access is explicitly native-user-only. Ordinary plugin
sessions cannot enumerate global provider metadata. Calls are timed, bound to
the activation, cancelled on removal, validated for owner/type/duplicate IDs,
and rechecked after completion. No arbitrary SQL, global plugin privilege or
AI mutation bypass is introduced. Providers truthfully advertise only read and
search. Complete typed domain schemas, general query/filter/sort, provider
mutation/events, per-collection grants and `milo.data.provider` declarations
remain outstanding; this is not full DS01.18 completion.

Verified: lease revocation, cancellation, owner spoofing and discovery isolation,
plus Data/Plugin Host/desktop package tests and Svelte contract checking.

## DS01.19 — Native Data Knowledge integration

The desktop lifecycle attaches Data as `milo.data` to the existing Knowledge
resolver, indexing scheduler, full-text search, graph and approved content
reader. Canonical resource types are `collection`, `record` and `view`; record
and view IDs use `collectionId:itemId`. Native resolution always checks
`milo.user` ownership. Private plugin-owned collections are not discoverable.
Record revision tokens bind schema and record revisions. Archive excludes
resources from the index. Search content omits attachments, references and
arbitrary JSON; it never expands a related resource implicitly.

Version 16 stores a coalescing, durable resource change projection and epoch.
It is backfilled transactionally on first startup. Record changes queue their
canonical identity; catalog changes invalidate collection/record/view
projections. Deleted resources remain in the feed so Knowledge can remove its
stale FTS/graph rows. The Knowledge index remains rebuildable and live-verified.
The native resource adapter supports resolve, preview, open and title search.
Agent resource content continues through the existing explicit approval,
revision and citation policy. Dedicated typed `data.*` Agent tools are not yet
implemented. Full paged relation traversal and record-specific open anchors
remain outstanding; the initial relation adapter retains the existing complete
64-edge limit and safely rejects larger snapshots.

Verified: canonical record resolution, revision-bound full-text indexing,
incremental feed and plugin-owned resource non-disclosure; desktop lifecycle
and Data/Plugin Host tests.

## Desktop forms and transfer verification

The shared UI form-field package owns conditional field rendering, defaults,
validation and JSON draft differences. The Data registry still owns physical
field types. RecordForm submits a patch on edit. The inspector loads full rows
even when saved views hide columns. Pages template settings use the shared
field controls. Temphia's form, multi-text, dirty-row and table search code was
adapted from dev cbe8c197. The MIT notice is in
`pkgs/ui/src/composites/form-field/Temphia-LICENSE`.

Record links open a collection and record by their composite ID. Agent tools
`get_data_schema` and `get_data_record` require one current-turn handle and
separate content approval. They return bounded Knowledge excerpts and cannot
expand related resources or mutate records.

Workbench settings export the current page with all fields. A versioned row
package requires the same collection ID and schema revision and preserves row
IDs. Plain JSON arrays use field names and create new IDs. Both modes are
insert-only, limited to 100 operations and bounded by the transport.
`record.preview` requires write permission and rolls the entire transaction
back. Commit rechecks constraints. A page package does not clone a collection.

The trusted Go host can use Backup, PreviewSnapshot and RestoreSnapshot for
a managed Data archive. The trusted Workbench invokes native file dialogs
and plugins have no snapshot access. Restore requires a new directory.
Snapshot verification covers schema versions, integrity and foreign keys.

The Pages bridge originally published a second copy of collections from
documents.sqlite. [DS04](../plugins/pages.md#ds04--pages-storage) replaces
that bridge with a Data-managed native repository. Cross-collection
packages and large-profile performance acceptance remain open.

## DS02 — Centralized Core Data Architecture

Desktop registers schemas before the lifecycle manager starts. Settings
precedes Data. Data opens the dynamic catalog, the registered native
namespaces in sorted order and the registered file catalog. Graph attaches
the Data provider during startup. The plugin host waits for Graph and
account initialization. Shutdown releases owners before Data closes stores.

| Storage | Authority and lifecycle |
| --- | --- |
| `data/data.sqlite` | Dynamic collections, typed records, views, indexes, relations, activity and durable change feeds. |
| `knowledge/knowledge.sqlite` | Graph owns resource projections, explicit links, derived edges, FTS5 documents and checkpoints. Providers own source records. |
| `accounts/accounts.sqlite` | Agent owns the host ID, account metadata and references to private credentials. |
| `audio/models` | Audio registers the Whisper model IDs, MIME types, byte counts and SHA-256 digests. Data verifies streams and publishes completed files atomically. |
| Configuration and credentials | Settings and private credential files stay under the configuration directory. |
| Runtime state | Tasks, notifications, action registrations, search providers and Agent streams use memory. Logs and temporary files remain system infrastructure. |
| Plugins | Existing plugin databases, attachments and packages retain their own lifecycle. |

The SQLite engine retains private file checks, WAL, foreign keys, busy
timeouts and transactional migrations. Each namespace has a single
registration and an isolated repository. The history table records the
owner, namespace and applied versions. Existing catalogs and knowledge
databases upgrade in place. Before an upgrade Data writes a private SQLite
backup under `backups/`. Validation runs before commit. Failed startup
closes opened stores. Transactions are atomic within a single database.

Graph keeps canonical source identities and rechecks authorization.
Published titles and FTS content are projections. The dynamic record feed
drives indexing. Explicit graph links retain their own provenance. Native
mutations emit host invalidations after commit. Dynamic collections retain
their durable feed and consumer cursors.

Under the existing account lock, Agent imports the private `accounts.json`
once. The original file is the pre-import backup. Token generations are
private files. Agent verifies their contents before committing metadata and
checks the imported rows inside the transaction. The profile row marks
completion. Missing credentials require a fresh sign-in.

The trusted host saves a ZIP archive with a versioned manifest, per-file
SHA-256, byte counts and SQLite versions. SQLite online backup captures
committed WAL state. Preview and restore check paths, checksums, integrity
and foreign keys. Restore creates a fresh profile directory. The archive
covers Data-managed databases and registered models. Configuration,
credentials, plugin storage and logs are outside its scope.

Verification includes native migration rollback and retry, account import
and redaction, graph persistence, search, dynamic record operations, model
integrity, backup and restore, and a Go source check for storage bypasses.
Linux verification passed with `task linux:verify`, including host and SDK
checks, Workbench tests, desktop integration, all six first-party plugin
packages and binding drift checks. The host race tests passed for Data,
Agent, Graph, Audio, Desktop and the plugin host. Interactive acceptance
with a live account and a large profile remains open.

## DS03 — Plugin Data SDK and schema registration

The Data catalog adds `data_plugin_schemas` at version 18. It binds a
package owner and local namespace to a stable collection ID, declaration
version and fingerprint. The owner-scoped foreign key protects registered
collections. The same transaction applies the existing field and index
operations and emits the existing Data invalidation on commit.

The host validates the declaration at install and registers it before
activation. Go and TypeScript resolve active namespaces through
`schema.resolve`. The new `data.store.schema` grant controls registration
and runtime schema operations. Pages used the grant for its former bridge
until DS04 replaced the bridge with a native repository.
[Plugin Data schemas](../../PLUGINS.md#plugin-data-schemas)

Linux verification passed with `task linux:verify` including the SDKs,
Workbench, desktop integration, all six plugin packages and binding drift.
Targeted race tests passed for registration, activation, permission checks
and Pages restart.

DS04 covers the Pages storage migration only. The Data backup now includes
`pages/pages.sqlite`. DS05 and Drive development are on hold. All plugins
except Pages retain their existing stores. No further plugin storage
migration is scheduled.

## DS06–DS09 — Data Platform

DS05 and Drive remain on hold. Pages is the active native Data consumer. The
provider registry can discover resources owned by other plugins while their
activation leases are available. Their storage remains with the domain owners.

| Stage | Implemented | Remaining |
| --- | --- | --- |
| DS06 | Canonical resource references, bounded federated metadata search across up to eight selected providers, filtered verified Graph neighbors, a shared reference kind for Data and Pages, and resource links in the Data inspector. Data owns typed reference indexes and domain owners produce native relations. | Typed provider query capabilities, relationship filtering and expansion across sources, a unified relation API with all provenance, and acceptance of those contracts through Graph, Search, Pages and Agent. |
| DS07 | Managed archives coordinate the catalog, registered native databases and immutable Audio model descriptors. The archive checks scope, ownership, schema history, entry sizes and checksums. The trusted desktop restore checks installed native schemas and runs their migrations in staging. Linux publishes the restored directory atomically and refuses an existing destination. | Full-profile archive and switching, portable preferences and metadata, offline unmanaged storage adapters, Settings, backup history, scheduling and retention. |
| DS08 | An explicitly provisioned pair can exchange transactional record mutations of one user-owned dynamic collection. The HTTPS adapter uses the existing authenticated packets, durable sequence positions, acknowledgement and retransmission. Imported records pass through the normal Data mutation path. Disjoint fields can merge and a conflicting transaction is retained for review. Acknowledged outgoing journal entries can be reclaimed. | Device enrollment and secret storage, desktop endpoint lifecycle and UI, native Pages changes, additional collections and object types, consistent initial snapshot and resumption, binary sync and conflict reconciliation across devices. |
| DS09 | The existing Data Explorer builds grouped typed filters and multi-field sorting, saves them in the existing view contract, and queries a navigable monthly date or UTC datetime grid through the usual pagination. Reference cells and inspector relations use shared resource links. | Native and Pages collection management through their owners, complete table keyboard and clipboard controls, streaming import and export, administration, and end-to-end Workbench acceptance. |

Managed archives include `pages/pages.sqlite` when the Pages schema is
registered. Settings, plugin packages and trust decisions, credentials,
device state, and unmanaged plugin databases are outside this scope. The
managed archive uses format 2. A restored folder is a separate data directory that can be opened by the host. A database whose owner is
unregistered is preserved with its archive-level validation. Domain schema
checks and migrations run when that owner is installed.

The record exchange adapter requires an existing matching collection and schema on
both sides. The trusted host supplies paired device IDs and a fresh shared key.
It mounts the handler on a TLS server and the client uses configured TLS trust.
One request exchanges at most one transaction in each direction. Repeating an
exchange after an interrupted response resumes from both durable checkpoints.
The adapter is currently a Go host facility. Milo does not start a listener or
persist the shared key through this interface. The available conflict decision
acknowledges the remote transaction while preserving the local version. Peers
may still require manual reconciliation. Managed snapshots scrub the paired
device identity and journal before publication.

Targeted Go verification covers references written through both Data and Pages,
Graph neighbors and backlinks, denied cross-owner lookup, and provider
deactivation with the stored reference preserved. Backup verification covers
WAL, a restored Pages database and a failed native migration that leaves the
target unpublished. The TLS exchange test uses two independent profile
directories and covers interrupted response, restart, duplicate delivery,
concurrent updates, conflicts, tombstone application and removal of device
pairing and journal state from the archive. A Playwright test exercises typed
filters and calendar month paging in the shared Explorer. Quick and full
`task ai:check` passed using `d5eb8cab` as the baseline.
`task linux:verify` passed the Linux build, plugin packaging and binding drift
checks. Race tests passed for Data, Graph and the linked Pages integration.

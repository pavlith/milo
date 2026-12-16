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

## K02 — native storage and provider leases

Desktop registers Knowledge with its existing lifecycle manager when a host
data directory is available. The database lives under
`<data>/knowledge/knowledge.sqlite`. It reuses the existing SQLite driver,
private file preparation, WAL and transactional schema migrations.
Like other registered modules, startup fails on a storage initialization
error; no database is silently reset. Android composition is unchanged.

The initial resources table uses (owner, type, id) as its primary key and
stores only an explicitly published title and opaque source revision.
Owners publish, inspect and remove their own projections using a live
scope-bound handle; no plugin database is opened. Revisions are opaque,
so publishers must deliver changes in domain commit order. Disabling an
owner cancels its lease and in-flight resolutions; its stored projections
remain until explicitly removed or reconciled by future provider adapters.
A trusted native caller must separately authorize access before live
resolution. The owning provider validates existence and access, and its
reply must match the requested reference. No stale-cache fallback is allowed.

This increment deliberately exposes no Wails facade, plugin grant, search
provider or agent tool. Existing plugins are not registered automatically.
K03 must add authorized host adapters, deletion/reconciliation and relations
before projections can be used in cross-plugin views. Full-text and vector
indexes and AI disclosure scopes remain separate stages.

Verification: unit and Desktop lifecycle tests added. SDK, Go, Linux CI and
native acceptance remain pending.

## K03a — directed relations and backlinks

The second SQLite migration creates a directed, typed relation index with
composite foreign keys to both resource projections. The source owner can
publish or remove its own outgoing edges. Link is idempotent, requires both
projections and rejects self-links; Unlink is idempotent. Explicit removal of
either projection cascades to its incident edges atomically. Provider shutdown
does not delete persisted projections or edges. Existing domain-owned links
remain authoritative in their own stores.

Trusted native consumers can request outgoing or incoming index candidates
with bounded keyset pagination (up to 100 edges per page). This is not a
permission or live-object lookup: the consumer must separately authorize the
seed and every endpoint, and resolve live data before any disclosure.
No graph results, titles or relationship metadata are exposed to plugins or
model providers in K03a. Cross-provider adapter registration, reconciliation,
authorization and plugin UI integration belong to K03b.

Verification: unit tests cover owner boundaries, missing endpoints, duplicate
links, self-links, backwards lookup, page limits, cascading deletion, K02
migration and persistence. Go/CI execution remains pending.

## K03b.1 — host provider adapter

A Desktop plugin may declare the reserved platform capability
`milo.knowledge.resource` version 1 with a single backend-only
`resolve` operation and the existing integration.provide grant. The
host binds the provider to its authenticated activation scope and uses
the existing integration/invoke transport. Peer-plugin requirements and
calls for this capability are rejected. The platform contract is not a
domain-specific identifier. Android's production composition is unchanged.

My Tasks is the first provider. Its resolver accepts a canonical task ref
and returns a minimal title and revision, or an explicit missing status.
It returns no notes or actions. It uses the owner's existing store and
does not change domain tables. Rebuild the Task plugin with this manifest.

Trusted native consumers must authorize a resource selection before calling
Resolve or Refresh. Refresh serializes refreshes per owner, writes only
validated live metadata, and removes the projection (including incident
index edges) only on an authoritative missing result. Errors and disabled
providers preserve the existing cache, which is not an authorization grant.
No automatic collection scan, model access or UI bridge is added.

Verification: host lifecycle, capability validation, task projection and
refresh/reconciliation tests added; SDK, Go, Linux CI and native acceptance
remain pending.

## K03b.2 — domain relation snapshots

The host-only capability now optionally declares a second read-only operation,
relations, returning a complete outgoing snapshot (maximum 64 edges).
Existing resolve-only providers remain valid on the new host. Rebuild the
Task plugin and host together: older hosts reject the expanded declaration.
Task snapshots read task_relations and task_links without changing either
table; symmetric related edges keep their canonical direction. Linked titles
are not exported. Incoming backlinks are derived from indexed outgoing edges,
so completeness requires refreshing the relevant source tasks.

Contacts (contact, person or organization), Mail (message, local numeric ID)
and Drive (entry, visible local file or folder) opt in to minimal lookups.
Mail exports a bounded normalized subject, not a body, and has no revision
token. Contact merge aliases remain unavailable pending canonical alias
reconciliation. Cloud Drive objects are not included.

Trusted native RefreshRelations requires explicit authorization of the seed
and every endpoint, fetches the source snapshot and refreshes each target.
An authoritative missing target is omitted, while a denial, malformed snapshot
or transient error prevents replacement. Previously refreshed metadata or
authoritative deletions may already have been committed. The final replacement
of outgoing projected edges is transactional and preserves explicit native
Link edges and unchanged edge sequence numbers. No plugin or model can call
these APIs. Cross-provider reads are not a distributed transaction; the index
is still a candidate cache, not an authorization or live-data guarantee.

Verification: reconciliation and task snapshot tests added; full Go, provider
transport and Linux acceptance remain pending. No background scan, graph UI
or automatic mutation-triggered refresh has been added.

## K03c.1 — desktop resource inspector

The trusted Workbench registers a Knowledge secondary view and a header action.
Enter a canonical resource URI and choose Inspect for minimal metadata or
Refresh links to authorize direct outgoing provider-declared resources and
reconcile their local index. Clicking a linked resource selects and inspects
that resource. The native method does not enumerate every plugin object.
It is not a plugin RPC, delegated agent action or model tool. No source body
or model disclosure is added; the trust boundary is the local Desktop user
and isolated plugin frames, not a multi-user ACL.

Inspect returns live results from the same authorized refresh operation,
never cached candidates, and distinguishes resolve-only providers from
unloaded or empty snapshots. Unavailable targets cause an error rather
than exposing stale edges. Missing targets are omitted. Cross-provider
reads remain non-atomic. Incoming/backlink validation, resource discovery
and mutation-triggered refresh remain future work.

The committed Wails binding uses the existing method-ID convention; the
repository generator must verify its exact output. Added inspection tests;
Linux build, frontend check and native acceptance remain pending.

## K03c.2 — resource discovery and verified backlinks

The inspector uses the existing native Search service. Tasks, contact
entries and local Drive entries publish canonical resource addresses in the
existing result resource field; group routes and cloud entries are not
converted into Knowledge references. Discovery only accepts addresses whose
owner matches the provider. Clicking a result resolves its actual resource
via the existing inspector. Mail retains direct URI and task-link discovery
rather than expanding the agent-visible search catalog.

An explicit Verify backlinks command scans up to eight indexed incoming
candidates per page. It rechecks the selected target, authorizes each source,
and validates its live outgoing snapshot before returning a live source
title. Stale edges are omitted. Unavailable sources produce an incomplete
indicator. The operation does not mutate the index, expose unrelated targets
or add agent tools. Results are not a complete reverse search of domain
stores. Native acceptance and generator verification remain pending.

Added discovery and backlink tests; no new dependencies. Rebuild updated
plugin packages. Alias reconciliation, Mail-only discovery, complete reverse
discovery and mutation-driven indexing remain follow-ups.

## Subsequent increments (proposed)

| Stage | Scope |
| --- | --- |
| K03c.3 | Mail-only discovery, alias reconciliation and indexing lifecycle |
| E01a | Shared editor document and adapter foundation (see [Editor foundation](editor.md)) |
| E01b.1 | Isolated Huly Svelte editor port and local kit (playground; verification pending) |
| E01b.2a | Explicit block identity and inert resource-reference nodes |
| E01b.2b | Slash command panel and keyboard navigation (browser acceptance pending) |
| E01b.3 | Browser acceptance, floating toolbar and distribution readiness before production integration |
| D01a | Independent Documents store and metadata lookup (see [Documents stage](documents.md)) |
| D01b.1 | Bounded document transport and SDK subprocess handlers |
| D01b.2 | Linux manifest and Huly Workbench editor; native acceptance pending |
| D02a | Transactional text-block identity catalog and metadata resolution |
| D02b | Document/block reference relations, block navigation and editing identity acceptance |
| D03–D04 | Typed collections and embedded views using existing View components |
| K04–K06 | Local graph view, full-text and optional vector indexing with explicit source scopes and deletion |
| AI06+ | Opt-in persistent chat and memory, bounded knowledge retrieval with provenance and existing approval flow |
| K07 | Hybrid retrieval and graph traversal for AI context |

Linux Desktop is the active target; Android remains frozen. Keep new contracts
additive and provider-owned, and avoid copying AGPL SiYuan implementation into
MIT code. Huly-derived code requires a separate applicable license review.

## LC08a — shared peer resource reference directory

Documents and My Tasks now share the first-party peer reference directory and
search/open helpers in the TypeScript SDK integrations module. Provider results
are bounded, deduplicated and validated as canonical ResourceRef identities;
labels are presentation-only. Search and open still use the caller's declared
capability grants and provider-owned operations, never the reserved host-only
Knowledge capability. Documents retains its local document/block resolution;
My Tasks retains its domain dependency semantics and current storage contract.

This is the first increment of LC08. Canonicalizing persisted task external
references and extending provider coverage are separate changes. No new graph
database, permissions, dependencies or schema migrations are introduced.
Frontend regression tests cover canonical matches, malformed provider replies,
cancellation and rejected open requests; runtime/build verification is pending.

## LC08b — canonical task resource links

My Tasks persists external targets as canonical ResourceRef URIs, with the
single references predicate. The domain owns link identity and cached display
title; Knowledge derives edges directly from the persisted URI. The schema
version 9 migration converts existing version 8 links transactionally without
resetting profiles. No legacy wire alias is retained. The generic link store
can represent document blocks, records and future resource types; current UI
search/open coverage and grants remain unchanged until provider unification.
Task dependency rules, cascade deletion, duplicate checks and the shared
64-edge bound are retained. Go regression tests are added; execution pending.

## LC08c.1 — owner/type-addressed peer reference providers

The shared capability milo.resource.references v1 is now used by Tasks, Mail,
Drive and Contacts, with explicit provider and resourceType request selectors.
The host validates the declared type, operations and activation, and never
substitutes another provider. A plugin may declare multiple resource types
with distinct owned handlers and navigation actions. The generic SDK no longer
embeds first-party owners or domain capability IDs. Documents and My Tasks use
the shared contract; their picker categories remain local until discovery is
added. contacts.directory remains a distinct domain API with a kind filter;
contacts.recipients and mail.compose are unchanged. The manifest requirement
now grants lookup/open to any opted-in provider of this shared contract, not
arbitrary actions or Knowledge access.

Host routing, SDK transport and architecture regression tests are included.
Documents provider registration, provider enumeration and the common picker
remain follow-ups. Rebuild affected plugins and host together; generator,
Go, frontend and full Linux verification remain pending.

## LC08c.2 — Documents reference providers

Documents registers document, block, collection and record on the shared
owner/type-addressed peer capability. Search is bounded to 24 live identity/title
matches; documents, collections and records support title and exact ID/URI
lookup, while blocks remain exact-address only. No document text, cell values
or arbitrary actions are exposed by the peer search contract. Opening a block
targets its owning document with an anchor. Opening a record targets its owning
collection with a record anchor, independent of filters or pagination.

My Tasks can select all four new resource types and persists the same canonical
references. Documents' own picker reuses the backend search helper through
owned data queries (peer routing excludes the source). Record navigation
loads a revision-checked row and its cells in the existing collection editor
without replacing the current view or draft. No schema or dependency changes.
Go and frontend regression tests are included; build and native acceptance
remain pending. Dynamic provider discovery is LC08c.3.

## LC09a — shared resource metadata contract

ResourceProjection (ref, title, opaque revision) is the common provider and
Knowledge service metadata shape. The Go protocol validates it at the provider
boundary and the Knowledge store reuses the same validation. TypeScript exports
the same shape and canonical URI helpers; the Workbench no longer maintains a
second reference parser.

ResourceDescriptor wraps a requested ref and the result of a live lookup:
available contains a matching ResourceProjection; missing and unavailable
contain no resource metadata. Missing is authoritative absence, not denial,
provider shutdown or transport failure. A descriptor grants no access. The
existing provider ResourceLookup wire contract (found/missing) is unchanged.
Title and revision limits are 512 and 128 UTF-8 bytes; empty revision is valid.

The shared Go/TypeScript fixtures cover all three states, mismatched identities,
invalid projections, extra fields and byte limits. No new resolver endpoint,
permissions, schema, cache or provider metadata fields are introduced here.
LC09b will connect the contract to authorized live resolution; LC09c will add
manifest-owned presentation metadata. Runtime verification remains pending.


## K04a — bounded local graph query

The native Knowledge service exposes a read-only breadth-first neighborhood
query starting at an explicitly selected canonical resource. Direction is
outgoing, incoming or both; depth is 0–4, nodes 1–128 and edges 1–256.
Nodes are deduplicated by ResourceRef, with minimum discovered hop distance;
edges retain their original source, target and predicate, even when followed
backwards. Outgoing candidates are sorted by canonical URI and predicate.
Cycles terminate. Every endpoint is authorized and resolved live, never
substituted with a cached title. Failed or denied branches are omitted and
flagged incomplete; missing targets are omitted. Caller cancellation aborts
the result. The internal 20-second deadline, 512 candidate budget and four
incoming index pages per expanded node bound traversal, with truncation
reported separately from incomplete branches. Depth is an intentional
neighborhood boundary, not truncation. No relation index mutation occurs.

Incoming edges are verified index candidates only; the graph is not a full
reverse domain scan or a global transaction. The native Desktop
KnowledgeGraph facade is local Workbench-only, sanitizes errors, and does
not add plugin or AI access. The Wails binding ID follows the existing
method hash convention; generator and runtime verification remain pending.
Added traversal and backlink regression tests. No dependencies or migrations.
K04b will consume this API in the interactive Svelte graph.


## K04b — reusable interactive graph surface

The View package exports a provider-neutral graph surface with deterministic
layered layout, directed SVG edges, typed node icons, theme chart colors,
pointer panning and dragging, wheel/toolbar zoom, fit and keyboard-selectable
node buttons. Layout and viewport math are separate pure modules. No physics
engine, graph library, native service dependency or persisted positions.
The Workbench Knowledge inspector explicitly loads a two-hop local graph
(both directions, 64 nodes, 128 edges), validates the result and adapts
canonical identities to generic node IDs. The selected resource can be
inspected through the existing inspector. Type labels and icons use active
manifest presentation, with a generic fallback. Graph errors and truncation
are visible and requests are cancellable. Incoming discovery retains K04a
index limitations. Dedicated graph editor, source navigation, configurable
depth, filters and global discovery remain subsequent work.
Layout/viewport tests added; browser and Linux acceptance pending.


## K04c — graph editor and node inspection

The Knowledge sidebar keeps discovery and direct resource inspection. Its graph
command opens a permanent, seed-addressed Workbench resource editor. Selecting
a node keeps the canvas mounted and displays its metadata and incident edges
from the bounded query; the lists are not complete provider relation scans.
Selecting a neighbor changes the selection; Focus graph opens or reuses a
graph editor for that seed. Editor sessions keep the last graph and selection
across tab switches; viewport and dragged positions are transient. Graph tabs
are not restored across application restarts at this stage.

The graph editor retains the live resource status, shared preview card and
navigation implemented by ResourceRequest: it uses the shared SDK reference
helpers and activation-checked dispatch rather than introducing another host
endpoint. Live subscriptions are scoped to the mounted graph. No plugin or
AI API, type-specific navigation table, dependencies or migrations are added.
English and Russian UI labels and a directional neighbor regression test are
included. Frontend checks, native build and browser acceptance pending.

## LC10a — universal relation identity

The existing Knowledge index, provider snapshots, graph and SDK share the
canonical directed ResourceRelation {source, target, kind} contract. The
identity is the triple of complete resource references and predicate, with
predicate semantics owned by the source provider. Reversing the endpoints
or changing the kind creates a different relation. Self-links, invalid
identities, noncanonical predicates and duplicate snapshot edges are rejected.

Provider wire formats and SQLite schema are unchanged. Compact ResourceEdge
values expand using the verified snapshot source. Revision-bound pages must
match the request and advance exactly; the service still rejects duplicates
across pages and rechecks the revision before index replacement. The SDK
contract is syntax only and does not authorize either endpoint. Existing
host-only Knowledge boundaries, provider opt-ins and live backlink checks
remain unchanged. No new peer or agent capability is introduced.

Shared Go/TypeScript fixtures verify direction, predicate length, source
binding and malformed values. Plugin-owned relation presentation metadata
and new authorized UI queries belong to later LC10 stages.


## K04d — bounded local exploration

The dedicated editor exposes depth 1–4 and incoming/outgoing/both direction.
Refresh applies those settings to a new seed query and clears branch
expansions only after success. Expand neighbors queries one hop from the
selected node, using the applied direction and existing bounded native API.
The client composes at most 16 active expansion snapshots, 128 visible nodes
and 256 visible directed edges. Identity and predicate deduplication,
revision-conflict rejection, truncation/incompleteness and reachability
pruning are explicit. Collapse removes the selected expansion's contribution;
shared nodes and edges retained by other reachable branches survive.
Incoming discovery still uses verified index candidates, not a global scan.

The generic graph reconciles new nodes against existing positions, retaining
dragged positions and viewport through expansion/collapse and tab switches.
Only initial mount auto-fits; Fit remains explicit. Back/Forward traverse
selection history within the current graph; entries removed by collapse or
refresh are pruned. These are transient editor-session states, not persisted
workspace data. Live metadata subscriptions are reconciled by node identity
instead of recreated for every expansion. No backend changes, migrations or
dependencies. Added composition and incremental layout tests; frontend and
Linux desktop runtime acceptance pending.

## LC10b — plugin-owned relation presentation

A host-only Knowledge provider with relations or relations-page may declare
optional relationTypes metadata in its own manifest. Each entry describes a
canonical kind and localized forward/inverse labels, with an optional icon.
The host checks uniqueness, size, kind grammar, translations and icon names.
Metadata never grants access, restricts provider snapshots or creates inverse
edges. Older providers without metadata still display their canonical kinds.

The native graph editor and inspector resolve labels by the source owner and
kind, including incoming links. Exact kinds win over families; a family named
relation matches relation-<id> with a nonempty suffix and the longest matching
family wins. Documents uses this for collection-defined relations, preserving
each definition's canonical predicate. Per-definition display names are not
included in public manifest metadata. Tasks and Documents declare their actual
emitted predicates. No second index, schema migration or agent API is added.


## K04e — graph resource and relation filters

The local graph editor exposes the existing FilterPopover with observed
provider, owner/type and source-owner/predicate facets. Options and counts
come from the entire loaded graph, not the filtered view. Manifest-localized
plugin/type names and live type presentation are reused, with canonical
fallbacks. Relation labels reuse the manifest-owned exact/family presentation catalog,
with the canonical predicate as fallback.
New facets default to enabled; obsolete exclusions are pruned on graph
replacement/collapse. Filters are per editor session, not workspace settings.

Filtering is a reversible projection over the composed graph: it never
queries the backend, mutates snapshots, changes expansion budgets or invents
links. The seed stays visible as an orientation anchor; hidden endpoints
remove their incident edges, and optional isolated-node filtering applies
after relation filtering. Missing/unavailable nodes may be hidden, pending
live resolutions are not considered missing. The inspector and navigation
use visible neighbors; hidden selection falls back to the seed and history
skips hidden entries. The generic Graph surface retains the full layout
while rendering only visible nodes, fits visible bounds, and optionally
emphasizes selected incident edges. Positions and viewport survive toggles.

Added facet/projection tests. No new dependencies, migrations, backend or
SDK changes. Frontend checks and Linux desktop acceptance pending.

## LC10c — universal native resource neighbors

The existing trusted Workbench ResourceRequest transport accepts the narrow
resource.relations method. ResourceNeighborQuery selects one canonical ref,
direction and continuation. Each result includes the full directed relation
and the verified live neighbor projection. Pages have at most eight candidate
edges, distinguish unsupported outgoing providers and incomplete results, and
indicate whether discovery used the existing incoming index.

Incoming queries reuse Backlinks, including verification against the source
provider's current domain snapshot. They do not scan unindexed domain stores.
Outgoing queries reuse the live graph snapshot reader, sorting by target URI
and predicate. A SHA-256 fingerprint binds continuations to the selected
identity, revision and complete edge set; a changed snapshot requires restart.
There is no cross-provider atomic snapshot, and unversioned providers cannot
promise the source stays unchanged during target reads. Missing targets are
omitted; denied or failed reads mark the page incomplete. Empty pages may
have a continuation because pagination counts candidates, not disclosed rows.

Both endpoints must opt into universal resource resolution. The API remains
native-only; peer frames and agent tools cannot call it. Reading does not
refresh or mutate the index. Explicit Inspect/RefreshRelations still performs
index reconciliation. No schema or provider manifest changes are required.


## K04f — global indexed graph

A Workbench-only GlobalGraph page scans at most eight resource rows and eight
relation candidates using independent index row cursors. No cached title or
unverified relation is exposed: each resource is resolved live, each relation
checked against its owning source's live snapshot, and both endpoints are
authorized. Stale/missing results are omitted and unavailable/denied results
flag incomplete. Pages contain at most 24 resources and eight edges. No index
writes, schema changes or enumeration of domain databases. Cursor positions
are best-effort across concurrent index writes, not a transaction snapshot;
refresh starts at the beginning when the first page is selected.

A dedicated singleton Global Knowledge Graph is available via the Knowledge
sidebar and command center. It shares the local graph renderer, inspector,
manifest presentation, live resolver and filters. Real nodes are grouped by
owner columns with no artificial root. Next/previous index pages replace the
bounded window rather than accumulate unbounded graph state. The local graph
command opens a seed-addressed neighborhood from a selected global node.
Global filters apply to the currently loaded page; no seed exception.
Index coverage remains dependent on existing publication/refresh mechanisms.
Full workspace discovery, aggregated clusters and AI retrieval are not
included. Backend and frontend regression tests added; binding generator,
build, and Linux runtime acceptance pending.

## LC10d — reusable resource relations UI

View exports ResourceRelations and ResourceRelationList with a presentation-only
loader, row label/icon callbacks and optional navigation. No SDK, domain or
host dependencies enter View. The native adapter maps validated neighbor
pages to rows. Incoming and outgoing loads are explicit, independent and
bounded to 16 pages / 128 displayed rows per direction. Continuation uses the
server snapshot; duplicate edge keys are merged without collapsing distinct
predicates. Empty candidate pages can still continue. A failed continuation
requires restart rather than mixing revisions. Identity/revision changes,
disabling and unmounting cancel pending operations.

Knowledge Inspector now uses the shared panel. The existing explicit refresh
links action still reconciles the index; browsing relations is read-only.
Graph ResourcePreview optionally exposes Properties / Relations; opening the
relations section does not automatically request data. The canvas neighbor
list still reflects the currently filtered graph, while the preview reads
live neighbors independently of canvas filters. Peer-plugin previews remain
unchanged unless their caller supplies an authorized loader. No new grants,
provider handlers or storage changes.


## K05a — knowledge search foundation

Trusted native SearchTitles discovers published resource titles with bounded
candidate/result counts, literal parameterized matching and deterministic
exact/prefix/substring candidate ordering. Every candidate is authorized and
resolved live; changed nonmatching titles and missing resources are omitted.
Results carry canonical resource provenance and live revision. No cached
content, index writes or agent access. SQLite ASCII case folding is a known
limitation; Unicode tokenization, FTS5, body projections, provider registration
and Workbench integration are deferred to K05b. SQL may scan the title table;
the candidate limit bounds returned rows, not scan work. Regression tests added.


## K05b — full-text index and explicit content projection

SQLite FTS5 unicode61 indexes titles automatically via resource triggers and
backfills existing projections in migration four. Optional host-only
search-content handlers export bounded revision-pinned plain text. The
Documents provider supports document text nodes only; no attributes,
attachments, linked content or collection cell values. Explicit Index search
content in Knowledge Inspector refreshes the selected resource and stores at
most 32768 UTF-8 bytes with a partial flag. Revision changes clear old text,
deletion cascades to the search document and FTS index. Search uses literal
Unicode words, BM25 title weighting, bounded candidates and plain snippets;
every hit is live resolved and checked against the indexed revision/title.
Body hits require an active content provider. The Knowledge sidebar merges
verified index results with existing Search Service discovery by canonical
URI. The global command palette registration, automatic body indexing and
graph-aware ranking remain later work. No new dependencies or agent access.
FTS driver/migration and generated bindings require CI verification.

## LC10f.1 — host-only AI resource context contract

Version one defines a metadata-only, single-seed, directed neighborhood
request with explicit limits: depth 0–2, 1–32 nodes, 1–64 edges and
1024–12000 UTF-8 JSON bytes. Each source is the existing canonical resource
reference and opaque revision; no secondary identity or content database.
Results preserve directed predicates, depth, truncation, incomplete results
and index-limited incoming discovery. Validation rejects duplicate nodes or
edges, foreign endpoints, disconnected nodes, invalid direction/depth and
oversized wire results. The Go encoder measures the actual escaped JSON;
the Workbench parser checks the original received bytes.

This is a contract, not an exposed service or an authorization decision.
No peer method, agent tool, manifest permission, document body/snippet or
model transport change. A later policy must bind user approval to exact
scope and recheck every endpoint before and during retrieval, then enforce
the disclosure budget before transmission. The existing verified graph
traversal is the intended underlying reader; indexed content is not
automatically eligible for AI disclosure. All titles and future content
remain untrusted data rather than instructions. Byte limits are not model
token limits; token budgeting belongs to context assembly.


## K05b.1 — durable automatic indexing lifecycle

The optional host-only index-changes operation is activation-bound and
returns at most four strictly ordered, unique own-resource references per
page, with a durable journal epoch. Documents migration ten coalesces saves
and deletion tombstones in a transactional per-document sequence journal;
existing documents are seeded. No raw content or peer-plugin notification
is in the feed. A provider opts in explicitly through its manifest.

Knowledge migration five stores an independent epoch/sequence checkpoint
per owner. One worker per opted-in active provider polls every three seconds;
a global two-slot semaphore bounds concurrent pages. The scheduler resolves
each reference and refreshes revision-pinned search content through existing
provider contracts. Missing resources cascade out of the index; other
failures retain the checkpoint and retry. Each successful item is
acknowledged after indexing, so crash recovery may replay safely. Provider
deactivation cancels the worker and rejects late checkpoint writes. Epoch
changes restart the feed; old candidates remain subject to live verification.

This phase automatically indexes document titles and document text only.
Block/collection/record/view change feeds, cross-provider relation refresh,
durable retry diagnostics and explicit global indexing settings remain
follow-ups. No cross-owner traversal or AI disclosure is introduced.
Manual indexing remains available. A permanently failing item can delay
later changes for that owner until corrected. Tests and migration/runtime
acceptance require CI verification.

## LC10f.2 — ephemeral AI resource access policy

The internal approval controller can mint a single-use policy only after
approval of the exact versioned request and explicit resource scope. The
seed is explicitly approved as part of the request. Additional resources
require an exact canonical reference or an explicitly approved exact
owner/type pair (no wildcard, owner-only or transitive grants). Scope
lists are copied and bounded; the approval cannot be reused, even through
copies of the handle or concurrent acquisition. Metadata is the only
permitted access kind in v1; all content access, including FTS snippets,
is denied. Approval lifetime is at most one minute, bounded by the parent
context and revocable at any time.

Acquisition binds every request field, including direction and budgets.
Retrieval must use the grant context and check scope before resolving
each endpoint, in addition to the provider's own live authorization.
The guarded encoder revalidates the result and all resource scopes before
encoding, enforces the existing wire budget, and rechecks the lifetime
before returning bytes. It is not a transport or a live provider check.
Caller integration must bind approval to the actual recipient/session,
discard buffered results after cancellation, and recheck before egress.
No UI approval workflow, RPC, agent tool, content grant or database
migration is introduced here. Bounded traversal is the next stage.


## K05b.2a — addressable document and task indexing

Documents migration eleven rotates the journal epoch and seeds all five
canonical types, including tombstones. Typed changes are coalesced by
(type,id). Document edits refresh active block metadata; block catalog
writes include removals. Collection revision changes enqueue dependent
record metadata/content, and view membership changes enqueue affected
embed blocks. Collection and view titles are indexed without copying
whole collection/view contents. Block content is selected by its persisted
ID and live effective revision; record content is restricted to live text
cells and property names in a collection-revision-pinned read transaction.
No reference labels, rollups, attachment contents or linked resources are
copied. The existing per-resource 32 KiB cap and scheduler limits apply.

Tasks migration ten adds a transactional coalescing title/metadata feed
including physical deletion. Notes are not copied in this stage: task
identities can be recreated after deletion, so a stronger revision identity
or explicit content verification is needed before caching task bodies.
Contacts alias/merge handling, Mail revisionless subjects and Drive
visibility/inherited deletion require separate provider work. No new
Knowledge schema, dependencies, AI content grants or cross-provider
automatic relation refresh. Large document/collection edits may enqueue
many resources, and repeated per-block parsing is bounded but not yet
batched. Added regression tests; CI/runtime validation pending.

## LC10f.3 — approved bounded graph traversal

TraverseAIContext consumes one traversal claim per acquired policy handle
and adapts the exact approved request to the existing read-only Graph
engine. Each seed and neighbor must pass both the explicit approval scope
and a mandatory trusted host authorization callback before resolution;
the owning domain retains its live authorization. Outgoing reads and
verified indexed backlinks reuse the same graph traversal and budgets.
Unapproved endpoints are omitted without resolving their metadata. No
full-text search, content handler or index refresh is called.

Before returning a local candidate result, the adapter validates graph
shape, rechecks every included endpoint's approval and host policy, and
resolves every projection again to reject missing, changed or unavailable
metadata. Cancellation, revoked approval or a changed included projection
fails closed without returning a partial candidate. This is not a
transactional snapshot of cross-provider relationships; edges are verified
during traversal, not atomically at final disclosure. No model transport
or RPC is registered. Candidate JSON can exceed the requested byte budget
until the later context assembly stage; the guarded encoder remains
mandatory and rejects oversized output. Final recipient binding and
egress checks still belong to agent integration.

## LC10f.4 — context assembly and estimated token budget

The acquired access handle assembles a trusted traversal candidate after
checking its complete scope. It first tries the complete canonical graph;
otherwise it retains the unchanged seed, ranks nodes by depth and canonical
URI, and admits each node only with a direction-compatible predecessor
edge already connected to the seed. Additional original predicates and
cycles are admitted after nodes, within the remaining budget. No invented
edges, rewritten titles, disconnected nodes or input mutation. Omitted
items set truncated; original incomplete and incoming-index flags survive.

Every trial is measured as escaped UTF-8 JSON. The approved byte limit is
hard; a separate trusted caller limit of 1–4096 estimated tokens uses the
provider-neutral heuristic ceil(JSON bytes / 3) + 32 envelope tokens.
This is not a tokenizer, billing estimate guarantee or total model context
limit. If the seed itself cannot fit, assembly returns a budget error and
no payload. The final guarded encoder rechecks scope, shape and grant
lifetime; the returned exact JSON and byte/token counts are local only.
The caller must bind the actual recipient and recheck authorization before
egress. No new transport, content access, dependencies or schema changes.


## K05b.2b — Contacts, Mail and Drive metadata feeds

All five native resource providers now opt in to automatic index changes.
Contacts migration three, Mail migration two and Drive migration five add
transactional coalescing feeds using the shared SDK local journal reader.
Contacts indexes canonical names only. A merged-away identity resolves as
missing for Knowledge; domain opening continues to follow the contact alias.
Existing aliases are seeded for cache cleanup. Mail indexes normalized
subjects of locally stored messages only; account/folder cascades generate
deletion changes, flag-only updates do not. No mail body, sender address,
draft or credential data is copied. Drive indexes local entry names only;
parent/trashed changes enqueue descendants through a recursive SQL query.
Live ancestry remains authoritative for trash and restoration. Cloud paths
and file contents are not enumerated or copied. Large subtree changes may
enqueue many identifiers in one transaction; the host consumes four per page.
Task notes and additional contact/mail/file content remain deliberately
deferred pending stronger content policy and revision guarantees.
No new host schema, agent permissions or dependencies. Regression tests
cover merge retirement, inherited visibility and cascading message deletion;
CI and desktop acceptance remain pending.


## K05b.3 — global Workbench Knowledge search

Desktop Knowledge contributions register a scoped Knowledge Index provider
in the existing Workbench search registry, with 25 results, 150 ms debounce
and the registry's five-second timeout. The native FTS query is shared with
the sidebar through one strict response parser. The parser bounds result
counts and snippets, validates projections and revision-bearing content
hits, rejects duplicates, and reconstructs trusted action references from
canonical resource identities. Results retain source owner/type, plain
snippet and partial-content marker. No provider-supplied route is executed.

Enter opens the original resource through a hidden owner-bound action that
resolves the selected identity live before invoking the existing trusted
resource opener. A selected result can also open its local graph through
the command center's secondary action footer, with existing node inspector
and resource preview. The generic registry accepts optional partial batches
and secondary actions while retaining compatibility with array providers;
the palette reports incomplete/truncated batches and validates action
availability with the result provider's owner. No nested interactive
controls inside listbox options. Existing plugin search groups remain
independent (cross-group duplicates may remain); the Knowledge sidebar
still deduplicates canonical URIs. Mobile and agent access unchanged.
No schema/dependency changes. Added parser and registry regression tests;
frontend build and Linux interaction acceptance pending.


## K05c — explicit graph-aware search

SearchGraph preserves verified FTS5 hit ordering and appends one-hop
neighbors from at most the first three direct hits, up to 25 total results.
Each seed uses the existing read-only Graph engine with eight nodes and
twelve edges; all expansion shares a three-second deadline. Incoming
discovery is limited to previously indexed and live-verified backlinks.
Direct hits win identity deduplication; related hits retain the highest
ranked seed and a deterministic directed incident edge. They contain live
metadata only, not text snippets. Authorization is checked before
resolution and again before related results are emitted; caller
cancellation discards the response. No index mutation or agent grants.

The Workbench exposes a scope-only Knowledge + related resources source;
ordinary all-source search never runs it. Knowledge Inspector exposes an
explicit checkbox. A common parser validates provenance against preceding
direct hits and rejects disconnected edges, duplicates and body-bearing
related hits. EN/RU descriptions distinguish related hits and edge direction.
Expansion is a bounded heuristic, not semantic ranking or a complete
workspace scan; direct matches can fill the result budget. No dependencies
or migrations. Backend/frontend regression tests added; binding regeneration,
build and Linux acceptance pending.


## LC11 — approved semantic content retrieval

| Stage | Implementation |
| --- | --- |
| LC11a | Host-only Go and TypeScript disclosure contract with canonical identity, revision binding, stable resource-local fragment IDs, plain-text kind, UTF-8 limits and explicit unsupported or partial outcomes. Search index projections remain a separate capability. |
| LC11b | Metadata and relations are separately scoped; excerpt access requires explicit content approval. Native approvals expire within one minute, bind to the current request and recipient, and are consumed once. Cancellation and provider lifecycle checks cover retrieval and egress. |
| LC11c | Documents expose owned text and headings, exact block text, collection schema, typed isolated record cells, approved Rollup values, and saved-view structure. Embedded resources, link targets and attachments require their own grants. |
| LC11d | Tasks, Contacts, Mail and local Drive export independent allowlisted projections. Mail attachment metadata comes from stored IMAP structure and reading an excerpt never fetches an attachment. Drive supports bounded metadata and reports file bodies as unsupported. |
| LC11e | Initial Agent discovery uses live title metadata. A local FTS5 review lets the user explicitly select exact, revision-pinned content matches to include in search results. The native context pipeline uses scoped FTS5/BM25, live verification, authorized outgoing relations and verified indexed backlinks. |
| LC11f | Deterministic ranking combines seed priority, exact titles, scoped FTS relevance, graph depth, relation relevance, resource type, owner diversity and live fragment relevance. Duplicate fragments are dropped and the metadata graph remains connected. |
| LC11g | The native receipt stores exact sent resources, excerpts, revisions, relations, inclusion depth and budgets locally. Active fragment citations use the format `[[fragment:milo://owner/type/id#fragmentId]]`; metadata citations use `[[source:milo://owner/type/id]]`. |
| LC11h | Contract and provider tests cover versioned content, lifecycle and visibility, scoped retrieval and ranking. HTTP transport tests use local mocks for OpenAI-compatible and ChatGPT Subscription payloads, with no external inference or real keys. |

Ask, Plan and Agent reuse current-turn search handles and the existing
confirmation and completion paths. The selected resource is the graph seed.
The exact approval list sets the maximum scope. A relation never grants
access to a resource, and graph expansion only uses the explicitly approved
scope. Local search review can include a source title only on explicit
selection and successful revision revalidation. Body snippets stay local.

At most four provider reads, 1024 UTF-8 bytes per excerpt, 12 graph nodes,
24 edges, depth 2, 6000 escaped JSON bytes and 2048 estimated tokens apply
to the combined context. The token estimate uses bytes as a provider-neutral
heuristic. Missing, stale, unsupported and omitted data can make the result
incomplete. Domain projections are read live. The process does not cache AI
excerpts or add an AI database, vector index, or dependencies.

Rollups read a bounded set of exact, same-owner record dependencies from
approved outgoing graph edges. Documents checks the complete live target
set in one transaction. If a target is missing, unapproved or stale, or
the computed line cannot fit without losing provenance, the rollup is
omitted and the excerpt is partial. The receipt includes revisions of the
records used for emitted values.

The Context Inspector displays the historical disclosure and links to the
current resource or graph. Block references open the document at the
block anchor, and record references open the collection at the record.
Only same-turn receipts can resolve an exact citation. The provider may
repeat information in its own replies, which remain in the chat history.
The host sends the raw receipt payload once.


### Verification and limits

The Linux verification path runs SDK and desktop checks, frontend tests,
plugin checks and tests, regenerated binding comparison, and production
builds. Local HTTP tests cover real Tasks and Drive projections in the
outbound request as well as both model transport formats. Agent and
Knowledge have targeted race coverage.

The first-party body index currently includes Documents projections.
Other plugins can still supply approved live fragments through Knowledge.
Mail can supply only the locally cached preview and attachment metadata. Existing cache rows with no reliable MIME envelope need a
normal sync before Knowledge can disclose body text. Drive supports local
entries and has no trusted file-text extraction path. Contact organizations
that are separate resources require their own exact scope.


## LC12 — advanced knowledge retrieval

| Stage | Implementation |
| --- | --- |
| LC12a | Revision-pinned multi-passage resource content; bounded aggregate UTF-8 bytes and stable provider fragment IDs. |
| LC12b | Owned collection schema and isolated records, views and approved computed dependencies. |
| LC12c | Bounded local Drive text extraction with MIME and encoding checks, excluding scripts and binary data. No automatic remote download. |
| LC12d | Ephemeral FTS5/BM25 ranking of authorized document passages, persistent block IDs, heading emphasis, bounded neighbors and Unicode fallback. |
| LC12e | Scoped multi-resource retrieval with live revision verification, graph ranking, owner diversity and duplicate suppression. |
| LC12f | Common native byte/token/resource/relation/depth/fragment/provider/time budgets and local usage receipt. |
| LC12g | Historical source explorer, exact receipt navigation and inert ambiguous fragment citations. See [Agent](agent.md#lc12g--historical-source-explorer). |
| LC12h | Regression matrix below, including in-flight invalidation and malicious multi-passage provider responses. |

The combined context is capped at 6000 serialized JSON bytes, 2048 estimated
tokens, 12 resources, 24 relations, depth 2, eight passages from at most four
content reads, 1024 aggregate text bytes per resource, 192 provider calls
and 30 seconds for retrieval. The metadata budget reserves room for text.
Token estimation is a heuristic, not a tokenizer. Cancellation or an
unverifiable final revision fails closed rather than returning an unsafe
partial result.

### LC12h — retrieval and security regression matrix

| Boundary | Regression coverage |
| --- | --- |
| Contract and stable identities | Go/TypeScript shared wire fixtures; document persistent block tests; exact revision, leaf/count/byte/dependency validation. |
| Retrieval quality | Scoped FTS5 and graph rank tests; actual ephemeral FTS5 heading weighting, Cyrillic matching, unsegmented Unicode fallback, literal query handling, adjacent passages and deterministic no-match fallback. |
| Multi-resource assembly | Approved outgoing dependencies, seed priority, scope rejection, document/block deduplication, escaped JSON and UTF-8 bounds. |
| Budgets and cancellation | Native call reserve, cancellation, bounded retrieval; frontend receipt rejects impossible call/read/time counts. |
| Authorization and lifecycle | Default-deny separate grants, approval replay, stale and deleted records, revocation/cancellation/permission loss during a read, provider deactivation and replacement. |
| Malicious provider | Invalid additional passage identity, revision, duplicate, nesting, byte overflow, unsupported status, dependency and position; whole invalid provider result discarded. |
| Provider egress and history | Local HTTP fixtures for API and subscription transports; native receipt and outbound payload reject malformed passages; raw context not replayed. Resource text remains untrusted tool data. |
| Citations and frontend | Receipt validation, same-turn isolation, ambiguous or fabricated fragment markers remain inert; groups and navigation derived only from delivered data; source content rendered as text. |

The regression tests verify transport roles and instruction separation,
not that every model will resist every prompt injection. No live model or
external account is required by these tests. The full Linux CI and
interactive browser/native Source Explorer acceptance are not yet verified.
No dependencies, migrations, bindings or provider-specific retrieval
services are introduced by this test increment.

## LC13a — resource content consolidation (partial)

The Go SDK now validates the first passage and each additional leaf against
the same revision-bound request without allocating a flattened assembly
slice. The TypeScript SDK represents additional passages as supported leaf
fragments, not recursive resource responses, and validates single and
multiple passages through the same entry point.

The shared resource-content wire fixture covers an exact aggregate UTF-8
byte limit and rejects duplicate fragment IDs, overflow, stale revisions,
different identities, nesting, unapproved dependency revisions, unsupported
children, excess fragment counts and unavailable responses with content.

The current wire format still uses the first passage plus `additional`.
The atomic migration to a `fragments` array across both SDKs, the Knowledge
service, Agent and all first-party providers remains open. This increment
does not change database schemas, approval scopes, public dependencies or
the protocol version.

Verification: the changed Go wire test passed in an isolated standard-library
package using the exact committed source and fixture. The committed
TypeScript resource module passed standalone strict type checking, and the
shared fixture assertions passed with Node. Full repository checks, bindings
and Linux production builds are not covered by these isolated checks.

### Flat provider response

LC13a replaces the first-passage-plus-additional wire shape with one
`fragments` array. The resource identity and exact revision belong to the
response; each fragment contains its stable ID, kind, bounded text, partial
state, optional position/heading and approved dependency revisions.
Unsupported responses use an explicit empty array. Old recursive responses
are not accepted. The document provider uses the same passage selection
path for one or multiple fragments; the full-text indexing projection
remains independent. Knowledge binds admitted fragments to the exact
resource identity in a distinct flat excerpt model, preserving the existing
model payload and receipt citation format.

Shared Go/TypeScript wire fixtures and provider/receipt regressions are
updated. Full repository checks and Linux production acceptance remain
pending.

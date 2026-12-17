# Pages

Pages is an independent Linux plugin that owns documents.sqlite and
uses the shared Milo block editor. Build with `task pages:package` and install
`plugins/pages/dist/package` in the Desktop plugin manager. Run
`task pages:verify` to check and test it.

D01b.2 adds the first user-facing implementation. Build, isolated-frame
editing and native acceptance are not yet confirmed. See the
[Documents stage](../../docs/stages/desktop/documents.md) for limitations.

Pages supports nested pages and folders, with an independent, persistent SQLite hierarchy. Existing documents become root pages; deleting a parent page promotes its children rather than deleting them. Canonical resource addresses remain unchanged.

## Record page bodies (P03 foundation)

Collection rows can open a dedicated page from collection and embedded collection views. One record owns one lazily created document body, distinct from its optional external block binding. The body uses the existing editor, block identities, autosave and recovery. The record title and document title synchronize transactionally. Removing the owning record or collection retires the body and its active blocks; direct document deletion is rejected. Record bodies are excluded from the workspace tree and page-move targets. Record links open the canonical record editor, including inline properties. The knowledge graph projects page blocks directly under the canonical record. Native acceptance remains pending.

Record pages show and edit collection-owned scalar properties, relation links, and live rollups above the rich text body. A new property applies to the whole collection. A property draft uses the existing record and collection CAS contract, retains input on an uncertain write, and requires explicit reload before retrying. The page editor and property mutations are mutually exclusive while a draft is open. Incoming relations are available through the existing backlinks component. Rollup values are read-only and use the existing collection computation engine.

Record pages support full-page opening, opening beside the current editor group (Side Peek), and opening in the host-owned resource dialog (Center Peek). All modes mount the same editor and use the same persistent document identity. Center Peek uses dialog close protection, blocks dismissal while writes or nested drafts are active, and can hand off a clean document to the full editor through the existing verified reference integration. Side Peek is a workbench split rather than a new sidebar subsystem. Reference routes requiring another modal remain subject to the host's single-dialog policy.

Record page navigation uses `record:<recordId>` as the stable workbench route and `milo://pavlith.document/record/<recordId>` as the shareable address. A record's body remains lazy: reference resolution and search are read-only, and the editor creates the body only on open. Existing document and block references to owned bodies are routed to the record editor (preserving block anchors). Breadcrumbs and previous/next navigation use the owning collection's default title/ID ordering, not a filtered or sorted saved view. Restored document-ID tabs hand off to the canonical record tab before mounting a second body editor; block anchors and recovery keep the same body identity.

Record duplication is a single SQLite transaction guarded by collection, record and body revisions. It copies active scalar properties, outgoing live relations, committed page content and presentation (icon, cover, width and small text). Fresh record/document/block IDs remap typed self references and local block links, including reference cells; external links and embedded collection identities are preserved. Incoming relations, favorite/lock/recent state, recovery drafts and exclusive external block bindings are not cloned. Unmaterialized records remain lazy. A failed operation rolls back the collection revision, cells, links and new body together. Duplicate is available in collection row menus and the record page menu.


## Collection templates

New record has a shared template picker in standalone and embedded collections.
The primary action applies the collection default; Empty record bypasses it. Manage
Templates creates, opens, duplicates, orders (through settings), assigns defaults and
confirms deletion. Save as template snapshots a clean record without changing it.
Board columns set their group value explicitly, overriding any template default.

Templates use a dedicated Workbench surface with the same page editor, autosave,
recovery and resources. Default properties and relations open a revision-checked
settings form. Templates are isolated snapshots, not public documents: their content
never enters search, backlinks or Knowledge. Instantiation creates fresh record,
document and block identities in one transaction. Outdated property kinds or deleted
relation targets are diagnosed and must be repaired explicitly. Deleting a template
or changing its defaults never updates previously created records.

Schema 7 adds the isolated template catalog and default uniqueness index. It does not
rewrite or remove existing record pages. No new dependencies. Native UI acceptance
remains pending; automated backend/transport tests run with `task pages:verify`.


Record knowledge uses versioned collection/body tokens, owned collection context,
scalar values and revision-pinned rollup dependencies. Advanced retrieval emits a
properties fragment and ranked block passages under the record URI. A verified
contains edge plus an approved block revision can deduplicate the same passage
across record/document/block resources and open its block anchor from a receipt.
Technical document addresses remain resolvable through the record editor.

The existing Agent action catalog delegates record creation/update and template
instantiation through exact user-approved arguments. Updates can preserve an
unobserved external block binding using `preserveBinding`; template mutations and
deletions are not delegated. Template selection requires an explicitly supplied ID
and revision; template bodies are never exposed through the user knowledge index.

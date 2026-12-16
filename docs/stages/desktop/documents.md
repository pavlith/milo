# Documents — D01

## D01a: private persistence

The independent Go module `plugins/document` owns `documents.sqlite` in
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

## Verification

D01a adds store, persistence, stale revision, tombstone, pagination,
projection and JSON boundary tests. The root verification task includes
the independent Documents backend. Go and Linux CI execution are pending.
This increment is a backend foundation, not an installed or usable
Documents plugin.

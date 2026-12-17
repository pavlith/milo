# Pages

Pages is an independent Linux plugin that owns documents.sqlite and
uses the shared Huly editor. Build with `task pages:package` and install
`plugins/pages/dist/package` in the Desktop plugin manager. Run
`task pages:verify` to check and test it.

D01b.2 adds the first user-facing implementation. Build, isolated-frame
editing and native acceptance are not yet confirmed. See the
[Documents stage](../../docs/stages/desktop/documents.md) for limitations.

Pages supports nested pages and folders, with an independent, persistent SQLite hierarchy. Existing documents become root pages; deleting a parent page promotes its children rather than deleting them. Canonical resource addresses remain unchanged.

## Record page bodies (P03 foundation)

Collection rows can open a dedicated page from collection and embedded collection views. One record owns one lazily created document body, distinct from its optional external block binding. The body uses the existing editor, block identities, autosave and recovery. The record title and document title synchronize transactionally. Removing the owning record or collection retires the body and its active blocks; direct document deletion is rejected. Record bodies are excluded from the workspace tree and page-move targets. Existing record links still open the collection details; the in-page property editor and canonical record navigation are subsequent work. The knowledge graph exposes a record-to-document containment edge. Native acceptance remains pending.

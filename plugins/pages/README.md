# Pages

Pages is an independent Linux plugin that owns documents.sqlite and
uses the shared Huly editor. Build with `task pages:package` and install
`plugins/pages/dist/package` in the Desktop plugin manager. Run
`task pages:verify` to check and test it.

D01b.2 adds the first user-facing implementation. Build, isolated-frame
editing and native acceptance are not yet confirmed. See the
[Documents stage](../../docs/stages/desktop/documents.md) for limitations.

Pages supports nested pages and folders, with an independent, persistent SQLite hierarchy. Existing documents become root pages; deleting a parent page promotes its children rather than deleting them. Canonical resource addresses remain unchanged.

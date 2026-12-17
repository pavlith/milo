# ED — Nootion-like shared editor experience

Baseline: Milo dev 56aa3b0, Nootion develop 13d4f36. Nootion is a behavior and visual reference, not a source port; keep the existing Huly attribution and license boundary. P04 is the unified sidebar and AP04 is advanced properties. ED extends P01–P03 and coordinates with P10–P12.

## Delivery stages

| Stage | Scope | Status |
| --- | --- | --- |
| ED01 | Borderless document surface, compact page chrome, contextual controls, existing compact editor mode | Initial implementation; verification pending |
| ED02 | Pointer-targeted nested block handle, plus and drag grip, keyboard access | Pending |
| ED03 | Searchable block menu, conversion, clipboard, color, canonical resource actions | Pending |
| ED04 | Slash menu with descriptions, icons, localized synonyms, viewport collision handling | Initial visual rows and EN/RU descriptions; collision handling pending |
| ED05 | Complete floating formatting, safe links and underline schema validation | Pending |
| ED06 | Multi-block selection, marquee, shift range and group actions | Pending |
| ED07 | Document typography, consistent theme tokens and narrow-pane layout | Initial document styles; verification pending |
| ED08 | Callout icons, column resizing, code highlighting, media and contextual table controls | Pending except existing baseline |
| ED09 | Universal resource mentions, async discovery and canonical references | Pending |
| ED10 | Subpage and linked views, toggle headings, additional rich nodes | Pending; coordinate with P11/P12 |
| ED11 | Host-mediated AI actions on selection | Pending |
| ED12 | Incremental editor decomposition and removal of redundant UI | Pending |
| ED13 | Browser and Linux WebKitGTK visual/interaction acceptance | Pending |

## ED01 initial delivery

The shared TextEditor accepts a document variant and keeps compact as the default. Pages (including record pages, peek and templates using the common Editor) opts into document mode. The document mode removes the border and permanent formatting toolbar, keeps table controls contextual, and retains existing slash commands, bubble formatting, keyboard history, reference tools and block actions. Page options contain explicit save, reload, reference/address tools and guarded trash actions; autosave status stays visible. Existing data schemas, stable IDs, revision guards, draft recovery and canonical resources remain unchanged.

Next: validate all previous operations through the new chrome, focus restoration, table selection, narrow panes, and scroll; improve handle targeting before adding new schemas. Visual equivalence is not yet asserted.

## Acceptance

Use existing shared editor and UI components; do not copy AGPL source into Milo. Validate Go and TypeScript schema parity for new nodes and marks. Preserve identity on moves, allocate fresh IDs on copies, enforce bounded transactions, support read-only and locked documents, and keep graph/index receipts correct. Run editor lifecycle tests, Pages verification, Svelte diagnostics, packaging and actual Linux pointer/keyboard checks. Distinguish source implementation from passing CI and native acceptance.

## ED04 initial visual delivery

The document slash menu now renders a command icon tile, title and localized hint per row, retaining the existing command registry, filtering and keyboard selection. Compact consumers keep their previous row layout. Viewport collision handling and native acceptance remain open.

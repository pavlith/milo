# Shared editor — E01

## E01a: stable document and engine boundary

The editor is a reusable package, not the Workbench tab lifecycle and not a
domain data store. The private MIT package `@milo-platform/editor` exposes
`document` and `adapter` without host bindings, plugin imports or new external
dependencies. Existing Task, Contact and Mail text fields are unchanged.

Store a versioned transport envelope around ProseMirror/Tiptap JSON. Preserve
custom node types, marks and attributes on round trips; never silently convert
an unknown extension to plain text. The envelope checks structure, size
(1 MiB), depth and value count, and rejects prototype-sensitive keys. It is
not the engine schema or a sanitizer. The selected engine must reject
unsupported or unsafe content without losing the source. Block identity,
persistent storage and authoritative links remain owned by Documents (D02),
not generated on each editor mount.

The adapter owns abort-bound mounting, snapshot isolation, read-only state,
focus and destruction. A factory resolving after its view closes is destroyed;
late callbacks cannot publish changes. The engine is injected at the
composition boundary; no alternative contenteditable implementation is added.

## Huly source audit and E01b extraction

Audited upstream revision
[a1dd19d](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc).

| Upstream source | Role |
| --- | --- |
| [TextEditor.svelte](https://github.com/hcengineering/platform/blob/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/plugins/text-editor-resources/src/components/TextEditor.svelte) | Core Svelte component, Tiptap creation, focus, content lifecycle |
| [StyledTextEditor.svelte](https://github.com/hcengineering/platform/blob/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/plugins/text-editor-resources/src/components/StyledTextEditor.svelte) | Toolbar/action wrapper and compact/full modes |
| [editor-kit.ts](https://github.com/hcengineering/platform/blob/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/plugins/text-editor-resources/src/kits/editor-kit.ts) | Huly extension composition |
| [package.json](https://github.com/hcengineering/platform/blob/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/plugins/text-editor-resources/package.json) | Svelte 4.2, Tiptap 2.11 and Huly workspace dependencies |

Huly's component calls markupToJSON and getMarkup; getMarkup serializes
editor JSON through Huly text-core. The actual component and editor kit depend
on Huly platform, presentation, core, text, UI, analytics and other services.
The existing Milo package boundary tests deliberately reject direct
@hcengineering imports. Do not remove that guard globally or add the entire
Huly workspace to Milo. Extract and adapt the selected upstream components
and extensions, with explicit replacement services and an isolated license
boundary. Preserve upstream copyright and EPL-2.0 notices, modified source
and applicable distribution obligations; do not relicense copied Huly code as
MIT. No Huly source code is copied in E01a. SiYuan is a model reference only.

E01b acceptance: actual Huly-derived Svelte component builds with Milo's
pinned Svelte 5 toolchain, Tiptap dependencies resolved in the root pnpm
lockfile, stable JSON round trips, schema validation, safe paste/link
handling, undo/redo, table and list editing, theme and localization,
lifecycle disposal, and Linux keyboard/focus smoke tests. Begin with the
non-collaborative component; replace Huly-specific attachment, model action,
reference and collaboration services with explicit local adapters. Keep
domain IDs and credentials out of the editor.

E01c: expose the component to the first consumer through the shared package
and validate migration of any existing plain-text field separately. Documents
will use the same component, block IDs and embedded collection node views.

## E01b.1 — local Huly port

`pkgs/editor-huly` is an isolated EPL-2.0 workspace package containing the
adapted upstream TextEditor.svelte, copyright notice, license and provenance.
It uses Milo's editor contract and UI toolbar, with StarterKit and normal
Tiptap tables. Tiptap 2.26.3 is pinned to the upstream audited core lockfile;
only its dependency closure was imported. No Huly platform dependencies,
remote services, collaboration, attachments or link extensions are enabled.
Schema checks reject unknown extensions rather than dropping their data,
and bound document-changing transactions. Ordinary schema-based clipboard
handling is used; browser paste and focus acceptance remain pending.

The development UI playground is the first consumer. Existing production
plugin editors and storage are unchanged. No durable block IDs or linked
collection node views are implemented in this increment. E01b.2 should
finish the toolbar and browser acceptance, then E01c can integrate a real
domain consumer. Before production distribution, include the EPL license
and modified source with the relevant distribution and verify notices.

## E01b.2a — addressable text blocks and resource references

The MIT editor contract now exports block identity validation and explicit
allocation. Paragraph, heading and codeBlock nodes may carry a 32-character
lowercase hex blockId. IDs must be unique inside a document. The document
owner allocates missing IDs at its own save/import boundary; opening the
editor does not allocate or silently repair persistent IDs. Drafts may
contain missing IDs. The editor preserves the attribute in JSON, does not
export it in HTML, and configures Tiptap not to retain it on split. Full
split/merge, paste, undo and deletion/alias semantics are still D02 acceptance
work. Structural table/list and embedded collection identities are deferred.

An inline resourceReference node stores the canonical SDK resource URI and
a bounded text label. The schema rejects malformed addresses, unsafe labels
and duplicate block IDs. It renders inert text in a span, not an href or
a host action. HTML paste does not import identity/reference metadata.
The editor exposes explicit insertion and a playground input; it never
resolves a resource, grants access or sends data to Knowledge/AI. A future
document owner must authorize and publish references separately.

The existing SDK resource parser is exported as a focused subpath; no new
external dependencies are added. Unit tests cover identity allocation,
round trips, malformed references and collisions. Browser interaction and
full CI are still pending. No production document store is added.

## E01b.2b — slash commands

The local Huly adapter now offers a keyboard-driven command panel for a
complete top-level paragraph starting with /. It filters commands by
English aliases and caller-provided localized labels. Arrow keys select,
Enter executes and Escape dismisses without deleting typed text. IME
composition is ignored. The panel is in the editor surface, not a floating
positioned menu. It contains paragraph, H1–H3, lists, quote, code, table
and resource-reference commands. No new external dependency is added.

Commands recheck the current editor range, dry-run their Tiptap chain and
group slash deletion and formatting in one transaction with a history
boundary. Text-type conversions preserve the existing text-block ID;
table replacement is disabled for a paragraph with a persistent ID.
Reference insertion waits for valid address and label; cancellation
retains the slash text. No command resolves a resource or invokes host
actions. This does not complete D02 identity behavior or browser acceptance.

Unit tests cover slash matching, query filtering, keyboard index movement
and refusal of stale/invalid input. Actual browser editing, pointer and
IME interactions, focus, history, floating toolbar and production
licensing/packaging still require acceptance.

## Verification

E01a contract tests cover transport round trips, malformed data and limits,
snapshot isolation, cancellation and late asynchronous mounts. Workspace
lockfile adds only an empty importer. Full pnpm/CI and native acceptance
remain pending; no usable Huly editor is shipped yet.

Linux CI run 49790056590 for E01a passed frontend type checking, editor
contract tests and Go Knowledge tests. It failed three bundled plugin host
tests because the bundled manifests retained sidebar actions targeting
removed Desktop views. The follow-up clears those Desktop-only actions in
Mail, Drive and Tasks, like Contacts, without relaxing host validation or
changing mobile UI code. The follow-up and E01b.1 still require CI confirmation.

## Unified editor package

The former `pkgs/editor-huly` package is now part of `pkgs/editor`. Consumers import the same component, schema and slash commands from `@milo-platform/editor/*`. The existing document, block and adapter contracts remain unchanged. The package preserves both MIT and EPL-2.0 licenses and source provenance; Documents packaging includes both licenses and the editor source. The root lockfile has a single editor importer. This consolidation does not change the pinned Tiptap version. Tiptap 3 migration and frozen-lockfile, type-check and browser verification remain separate acceptance work.

## Tiptap 3 migration

The shared editor targets Tiptap 3.35.2. Table extensions now come from the single table package. The v3 StarterKit additions that would change the existing schema or editing behavior (Link, Underline, TrailingNode and ListKeymap) are disabled. The ordered-list and table-cell/header extensions keep the existing v1 JSON attributes. Existing resource reference, block identity and document limits remain in place. The root pnpm v9 lockfile has been updated with the complete 43-package editor dependency closure from published pnpm lockfiles, cross-checking each SHA-512 integrity against at least one other lockfile (including the existing Milo lockfile where applicable). Obsolete editor-only dependencies were removed without upgrading unrelated workspace dependencies. npm access is unavailable in the editing environment, so this is a manually reconstructed lockfile, not a local pnpm-generated result. Frozen-lockfile installation, type checking, editor tests and Linux/browser acceptance still require CI confirmation.


## LC13 — current editor kit

`@milo-platform/editor` uses Tiptap 3 StarterKit for ordered lists and the
official table extensions. The shared validator bounds the list style and
table alignment values and validates block IDs and inert resource references
before rendering. The rendering surface uses the internal editor lifecycle
adapter. [Source notice](../../../pkgs/editor/NOTICE.md) · [Release consolidation](lc13.md)

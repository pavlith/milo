# IDE framework consolidation

The desktop target is a host-neutral `@pavlith/ide` with
`@milo-platform/workbench` providing Milo adapters. Existing mobile code remains frozen.
Plugin permission boundaries and owner-scoped cleanup remain host responsibilities.

## Current handoff — shared runtime and desktop consumer

Baseline before this increment: `0a4c2a20` on `dev`, clean working tree.
IDE04/05 composites, theme storage, Monaco policy and shell persistence were
already implemented and were not rebuilt.

Implemented:

- The mature Milo registry graph moved to `pkgs/ide/src/runtime`: universal
  EditorInput/registry/sessions, lazy renderers, preview/pinned/dirty-close,
  reopen, command/menu/search registries, owner-scoped contributions and lifetime.
  Workbench exports the same objects as adapters; it has no second implementation.
- Desktop and shared presentation moved to IDE. Milo desktop imports IDE header,
  layout, activities, sidebars, editor area, panel, status bar, menus, command center
  and presentation directly. Native controls, service/AI/plugin integration and
  permissions remain host-owned. Mobile implementation files are unchanged; three
  typed component exports and the shared context preserve its composition.
- Universal editor groups support nested horizontal/vertical splits (bounded to
  32 groups), stable group/split IDs, measured ratios, topology/session metadata
  restoration, equal-share divider reset and transient maximization without
  unmounting drafts. Invalid/foreign topology fails validation before restoration.
  Closing/moving/merging groups retains unrelated tabs and sessions and a single
  preview per destination. Focus targets include the runtime instance ID.
- Editor area uses the existing IDE recursive renderer. Measurement updates skip
  unchanged snapshots to avoid a render/report loop. Shell PaneForge persistence
  remains independent of editor topology. Native profile keys are preserved.
- The text-workspace facade allocates Monaco models on first use, reconciles only
  open documents and retains in-memory view state outside remounting editor views.
  It still eagerly imports Monaco and retains its separate runtime (see below).
- `task ide:check`, `ide:test`, `ide:build`, `ide:test:browser`, `ide:test:package`, `ide:verify` and Linux
  workflow verification are added. AI diff selection checks IDE/shared consumers
  without selecting Go solely because a TypeScript package changed. Actual SDK
  and backend changes retain Go checks. Root workspace dependencies/lockfile updated.
- Removed unused ID_APP and IDE's duplicate shadcn generator config. Renamed demo
  title and welcome keys. The old browser workspace storage key intentionally
  remains: changing its label is not justification for losing user workspace data.

Verification: 71 IDE unit tests, 465 frontend tests and 12 Playwright tests passed;
IDE and frontend Svelte checks passed with one existing warning each. Both IDE and
frontend production builds passed. Localization, AI workflow tests (7), YAML/docs
validation and diff whitespace checks passed. Browser coverage includes two
standalone universal editor areas, nested splits, keyboard resize, measured model
updates and mounted draft retention through maximization. Unit regressions cover
multi-group move/close/merge, malformed topology and unchanged measurement updates.
IDE and its shared dependencies also packed successfully, and an isolated Svelte consumer built from those tarballs outside the workspace (runtime and recursive renderer; not a full native shell acceptance). View/Data Contract now have publishable file lists and project license copies. `ide:test:package` reproduces this offline using installed dependency versions. The large Monaco demo chunk warning remains. No Go/backend/Android code changed;
full Linux native/WebKitGTK verification and hosted CI execution were not run.

### Remaining implementation — do not mark IDE06–IDE15 complete

Continue in three blocks, reading only the affected contracts and changes since
this handoff. Do not copy the moved runtime back into Workbench or create another
registry. Keep `src/mobile` frozen and preserve host plugin permission checks.

1. **Finish convergence of text and universal hosts (IDE06–IDE10, IDE14).**
   `src/lib/core/provider.ts`, `workbench/state.svelte.ts`, `editor/state.svelte.ts`,
   `commands/` and `extensions/` still implement the file-oriented facade separately.
   Replace that internal graph with the shared runtime and implement Monaco as a
   resource/session adapter. Keep Tiptap in Editor and reuse Milo's existing provider.
   Complete durable view-state/focus restoration, presets and facade Zen/Focus Mode.
   Extract concrete host capabilities from existing browser/native adapters and
   wire them to the shared runtime; interface-only stubs do not count as completion.
   Adopt ThemeRegistry in Milo's actual theme composition. Extend command context
   conditions where real consumers need them, keeping owner checks at dispatch.
2. **Complete consumer/UI/performance work (IDE04, IDE11–IDE12).**
   The moved desktop editor tabs still use their mature tab/menu presentation;
   consume UI EditorTabs without losing pinned/dirty/drag/menu behavior. Finish
   lazy Monaco/workers, lazy contribution disposal and view-state acceptance.
   Remove remaining hardcoded captions; EN/RU and accessibility acceptance remain.
   Virtualize only measured large-list/tree use cases. Keep the explicit global
   Monaco theme policy and preserve browser storage records.
3. **Release and acceptance (IDE11, IDE13, IDE15).**
   Broaden the passing isolated tarball smoke to the complete shell and styling,
   validate declarations and explicit exports, and make the PaneForge patch policy
   portable outside the root workspace; current source exports and the focused
   consumer build are not full npm release acceptance. Complete original theme/icon/code attribution
   inventory (the existing IDE LICENSE alone is not a completed audit). Run real
   Linux/WebKitGTK and plugin/AI acceptance and record the actual CI run. Remove
   obsolete code only after its consumers migrate. Then update completion statuses.

Verification economy: after block 1 run IDE/frontend checks and targeted runtime
regressions; after block 2 run affected UI/browser regressions. At release run one
`ide:verify`, frontend check/test/build and Linux verification when available.
Do not repeat successful heavy builds unless affected code changes. Commit logical
blocks and keep this handoff current; report failures with bounded log excerpts.

## Implementation history

## IDE04.2 — Shared composites and tree (in progress)

Implemented the shared `InteractiveTree` in `@milo-platform/view/tree`, composed
from the existing disclosure TreeView. It owns keyed recursive rendering,
selection, arrow/Home/End navigation, expansion, lazy-load deduplication and error
reporting, internal drag/drop with descendant rejection, and an optional F2 rename
callback. Callers own data, expanded/loaded keys, persistence, rename UI and menus.
`renderTitle` customizes content; `wrapRow` adds context menus without coupling View
to the IDE. `isLeaf: false` marks unloaded branches. Async completions after disposal
are ignored. This is not yet a virtualized tree or a multi-selection tree.

Both IDE's generic tree and Explorer now consume this implementation. Explorer
retains file icons, dirty markers, context actions, folder expansion state and
host file operations. Resource transfers between Explorer and editor tabs use a
new instance-scoped payload; another workbench cannot resolve the same path or
group ID from it. Old Molecule transfer payloads are no longer accepted.
The generic IDE tree types are now `TreeProps` and `TreeNodeItem`.

IDE SearchInput composes UI SearchInput and requires localized search/clear labels.
`cn` uses UI's utility. IDE's checking tsconfig accepts the shared packages' `.ts`
imports and emits no files.

Verification: IDE svelte-check and frontend check passed (one existing warning
in each); all 57 IDE unit tests passed across 13 files, including two resource-transfer
isolation/malformed-payload checks. `git diff --check` passed. Browser and native Linux
interaction acceptance remain pending, especially keyboard/context-menu focus,
file moves and cross-instance drops.

### Shared toolbar, actions and overlays

UI Toolbar now offers opt-in keyboard navigation and vertical orientation. Its
existing consumers retain their group semantics by default. Navigation skips
hidden/disabled actions, preserves text editing and respects nested toolbars and
prevented events. UI ActionBar receives typed actions and explicit execution and
shortcut callbacks; IDE's adapter retains its command runtime.

IDE breadcrumbs use UI Breadcrumbs with a localized accessible name. IDE Modal
uses the canonical ModalDialog header and close control. ModalDialog can hide its
header close action without changing Escape/outside dismissal policy.

UI CommandPicker composes Command primitives with caller-owned filtering, stable
item keys, rendering, selection and query state. Command Palette, Quick Open and
Monaco Quick Access consume it; the local PickerDialog implementation is removed.
It preserves initial query support, keyboard selection and modal focus restoration.

The built-in Russian dictionary covers all current English dictionary keys. The
new breadcrumb and picker labels and existing dialog action labels use both
languages. Remaining hardcoded captions elsewhere still belong to IDE12.

Verification for this increment: IDE and frontend svelte-check passed (one existing
warning each), 57 IDE unit tests passed, and all 6 Playwright browser tests passed,
including the recursive layout regression, scoped modal focus/portals, toolbar
navigation and caller-filtered picker selection. A stale UI package test expected
Tailwind mappings directly in the theme entrypoint; it now follows CSS imports
using the test's existing helper. Native Linux acceptance remains pending.

### Editor tabs and settings

`@milo-platform/ui/editor-tabs` owns EditorTabs and EditorToolbar. It composes
UI Tabs and Toolbar with keyboard selection, localized close labels, optional dirty
markers, tab-menu and title snippets, and host callbacks for selection, close and
resource drag/drop. A single content region stays mounted across tab selection;
the host still owns editor sessions and dirty-close decisions. After a successful
header close, focus moves to the remaining selected tab when the removed control
would otherwise leave focus on the document body. A cancelled close leaves the tab.

IDE EditorGroup now uses this composition. Its document-object keys survive file
renames and avoid collisions between a workspace file and the synthetic settings
file. Monaco mounting, custom editor selection, menus, commands and scoped drag
payloads remain IDE responsibilities. This does not introduce universal editor
inputs, pinned/preview tabs or a migration of Milo's desktop editor runtime.

IDE Settings now uses SettingsGroup, SettingsChoice, SettingsToggle and SettingsRow.
The font-size number input uses the existing Preferences validator to clamp values
to 10–32. Both dictionaries cover the new settings, tabs and toolbar labels.
Unused local List/Item components and their prop exports were removed; callers use
View ListView/ListItem directly, or UI CommandPicker for keyboard-driven pickers.
No compatibility aliases remain for those pre-release exports.

Verification: IDE/frontend svelte-check passed with one existing warning each;
all 57 unit tests and all 8 browser tests passed. New interaction checks cover
persistent tab content, keyboard selection, cancelled/successful close and focus,
Russian settings controls, numeric bounds and live language switching.
`task i18n:check`, the 12 UI package checks and `git diff --check` also passed. Native
Linux acceptance and Tree-specific browser acceptance remain pending.

The planned IDE04 composites are implemented or already compose their canonical
UI/View primitive (including Scrollbar/ScrollArea). Broader consumer migration,
inline tree rename presentation, virtualized lists/trees, and accessibility
acceptance remain separate work. IDE05 is in progress, followed by
completion of the existing recursive layout engine in IDE06.

## IDE05 — Theme foundation (in progress)

Theme now exports a host-neutral `ThemeRegistry<T>` with duplicate rejection,
owner registration disposers, updates, lazy-load deduplication/retry and cancellation.
Removed/replaced loaders cannot resurrect contributions. It accepts a reactive Map
as backing storage without depending on Svelte or Monaco. IDE uses this catalog;
its extension cleanup releases registrations through the same contract.

Built-in theme metadata stays synchronous; JSON palettes/token rules use literal
lazy imports. Loading the selected shell/editor palettes updates reactive consumers.
While loading, built-in Monaco bases and the semantic shell resolver supply colors.
Errors reach IDE notifications; failed loads can be retried through the catalog or
`Themes.reload()`. VS Code normalization inherits Monaco's base palette rather than
preloading the full built-in theme catalog for fallback colors.

The existing `theme` preference selects the shell. New `editorTheme` defaults to an
empty string (follow shell); an explicit ID selects the editor palette independently.
`system` follows prefers-color-scheme, with a mount-owned media listener. Light,
Dark and High Contrast remain available. `density` uses the shared compact,
comfortable and touch values. IDE uses foundation font/density tokens and passes
density to all scoped UI portal wrappers; overlays inherit the owner's color scheme.
New preference controls and mode labels have English and Russian translations.

### Monaco policy

Within one IDE/Monaco module on a page, the first available participant supplies
the initial theme; the last focused IDE then owns the single global Monaco theme.
Inactive IDE preference changes update its pending palette without overriding the
active owner. Its shell remains independent. On active-owner disposal the most
recently focused live participant resumes. When no participants remain, the last
applied theme stays in Monaco; no external page theme is assumed or restored.

Each live participant uses a distinct definition name, preventing collisions when
custom themes share IDs. Released names are reused to bound retained Monaco theme
definitions across repeated mounts. New editor creation reapplies the coordinator's
current palette. This is an explicit shared-editor-theme policy, not per-editor
color isolation. Coordinating other applications that call Monaco.setTheme directly
is outside this API.

Verification: 62 unit tests passed (including lazy-load removal/replacement,
retry, separate shell/editor selection, real JSON loading, System listener cleanup
and Monaco ownership transitions). All 9 browser tests passed, including independent
portal density. IDE/frontend checks, localization validation, 12 UI package checks
and the IDE production build passed. Existing Svelte warnings and the large Monaco
bundle warning remain. The build emits theme JSON as separate lazy chunks.

### User theme import and persistence

Settings imports bounded JSON palettes and scoped token rules, lists user themes
through View and confirms deletion. Imports cannot resolve external includes or
load code. HEX validation, bounded labels/scopes, a 2 MiB file limit, 64-theme
limit and 8 MiB snapshot limit protect this data path. IDs use the reserved `user:`
namespace. Duplicate imports fail without replacing an existing theme.

`Workspace.themeStorage` supplies a version-1 initial snapshot and an optional
`save(snapshot, signal)` callback. Initial snapshots are fully validated before
registration; unknown versions and malformed data fail safely without writes.
The host owns atomic durable replacement. Import/delete persist before publishing
catalog changes. Write failures retain runtime state and selections; aborted/closed
runtimes never apply a late completion. Overlapping mutations are rejected.
Without a save callback the UI explicitly identifies session-only themes.
`Themes.reset()` resets selections while preserving owned registrations.

The browser demo stores themes under a separate key next to its existing workspace
and settings. Existing workspace/profile keys are preserved. Its display name is
now Milo IDE. Generated Playwright results are no longer tracked by Git.

Verification for this increment: 66 IDE unit tests passed, including round-trip
restoration, failed import/deletion writes, duplicate IDs, disposed async saves and
incompatible versions. All 10 browser tests passed, including Settings import and
confirmed removal. IDE/frontend checks, localization, 12 UI package checks and the
production build passed (existing warning limits remain as above).

Remaining IDE05: adopt the shared catalog in Milo's desktop composition (IDE14)
and complete contrast/typography acceptance.
Native Linux and a real two-Workbench Monaco focus regression remain pending;
the ownership service is covered with a controlled Monaco sink. Android is unchanged.

## IDE06 — Measured layout and host persistence (in progress)

The existing recursive renderer now resolves percent/pixel/flex sizes against its
measured extent and synchronizes logical changes into mounted PaneGroups. Renderer
reports actual post-layout sizes to LayoutRuntime. It observes both the normal
`onLayoutChange` callback and PaneForge's reactive `getLayout()` state: imperative
`setLayout()` does not emit that callback in the installed PaneForge version.
Reports wait for the Svelte update to settle before mapping ordered pane IDs.
Removed renderers ignore late reports; ResizeObservers are mount-owned.

Measured shell weights normalize to percentages and retain reserved shares for
hidden/collapsed siblings. Hide/show and snapshot restore reproduce the visible
ratios. Pixel inputs are interpreted against the current extent and become measured
percentages. Editor-group ratios are retained while this runtime is alive and
redistributed when its group membership changes. They are not restored across
sessions without the future editor-session/topology contract.

Bottom Panel maximization keeps the editor subtree mounted in an inert, hidden,
zero-sized transient pane. Returning restores editor content/view state. The saved
shell retains its normal sizes; transient maximized sizes never overwrite them.
Collapse/expand presentation now agrees with effective runtime visibility while
`isHidden` continues to mean the explicit hidden flag.

### Durable shell contract

`Layout.snapshot()` and validated `restore(snapshot)` use a version-1
WorkbenchLayoutSnapshot containing the shell tree, selected primary/secondary/panel
views, editor direction and maximized-panel state. Restoration reconciles the
current known shell regions and rejects unknown topology/schema before mutation.
Appearance/chrome preferences remain in Settings; documents and editor sessions
remain in EditorState. This is not a full application/session backup.

`Workspace.layoutStorage` accepts an initial snapshot and a host-owned atomic
`save(snapshot, signal)` callback. Unknown/corrupt initial snapshots fail safely
before writes. Live changes debounce for 150 ms, serialize writes and coalesce
intermediate states. A failed write leaves UI state intact and keeps the latest
snapshot for retry. Settings provides save/retry and reset actions in English and
Russian; hosts without storage are explicitly identified as session-only.

`await api.layout.flush()` captures mounted pane sizes and waits for queued writes,
returning false on failure. Hosts should await it before graceful shutdown when
final layout durability is required. Runtime disposal cancels timers and signals
in-flight work; it does not block editor cleanup waiting for a storage callback.
The browser demo stores the snapshot under a separate layout key without changing
existing workspace/settings/theme records.

Verification: 71 IDE unit tests passed, including shape validation, measured mixed
units, round-trip shell restoration, collapse/selection, write serialization,
coalescing, failure retry and disposal cancellation. All 11 browser tests passed,
including imperative and keyboard resize, measured-model agreement, hide/show and
restore, and mounted draft preservation during panel maximization. IDE type checks
passed with the existing fixture warning. Production build and localization checks passed. The existing large Monaco chunk
warning remains.

Remaining IDE06: arbitrary nested editor topology, durable editor-session/group
restoration, focus restoration, presets and Zen/Focus Mode. Native Linux/WebKitGTK
acceptance is still pending. Mobile remains unchanged.

## Following stages

- IDE05: shared theme registry, shell/editor themes and explicit Monaco global-theme policy.
- IDE06: synchronize PaneForge sizes and runtime snapshots, persistence, focus restoration and nested editor splits; preserve the existing recursive renderer.
- IDE07: resource/editor registry, sessions, view state and dirty-close lifecycle.
- IDE08–IDE10: shared commands/context keys, contributions and host capabilities.
- IDE11–IDE12: lazy Monaco/models, packaging/license audit, Russian localization and accessibility.
- IDE13: grow focused verification alongside implementation and integrate Taskfile/CI.
- IDE14: migrate the Milo desktop shell to IDE through adapters.
- IDE15: remove remaining pre-release legacy and verify release packaging.

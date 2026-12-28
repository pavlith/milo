# IDE framework consolidation

The desktop target is a host-neutral `@pavlith/ide` with
`@milo-platform/workbench` providing Milo adapters. Existing mobile code remains frozen.
Plugin permission boundaries and owner-scoped cleanup remain host responsibilities.

## Desktop settings search and navigation

The dialog and Command Center share a localized index for settings pages,
sections and fields. Selecting a result focuses the target control. Plugin
pages retain drafts across section changes and prompt before discarding edits.

On dev, frontend and IDE type checks, localization, 490 frontend tests,
99 IDE tests and eight Chromium settings scenarios passed. The browser
scenarios covered Drive, Contact and Mail drafts, appearance reset, Graph
preferences and AI controls. Native Linux WebKit acceptance remains pending.

The follow-up added search destinations for system and appearance groups,
cleared the SMTP draft flag when edits were reverted and widened choice
controls in narrow Desktop settings. Frontend and SDK checks, localization,
490 frontend tests, 99 IDE tests, SDK tests and nine Chromium scenarios
passed. The frontend and Contact, Drive, Mail and Pages packages built.
The Russian high-contrast appearance page was inspected at 410 × 475
with touch density.

The Command Center and Settings dialog now share the live destination index
for search and action validation. Desktop restores appearance from the WebView
profile and retains the AI provider selection across restarts. A fresh Desktop
host reopened the same profile and restored language, notification preferences,
editor status and the complete audio configuration. Chromium exercised search
through the command surface, plugin frames, focus restoration and page reloads
for appearance, Graph and AI. All 12 scenarios passed. The frontend build,
type and localization checks, 490 frontend tests, 99 IDE tests and Go tests
for Desktop, Settings and Audio passed. Native WebKit window acceptance remains
pending.

## IDE07a–IDE07k — Sidebar rendering and plugin lifecycle

On `dev`, `b3664661` and `32d88ead` keep visited primary panes in mount order
and retain contextual secondary panes while their contributions remain registered.
The host applies semantic colors before loading each sandboxed document. Connected
surfaces reveal on SDK readiness. Static documents use a bounded fallback.
Hidden views defer invalidations and Drive pauses presentation polling.
Contacts opts into eviction after restoring navigation and scroll. Other plugin
views remain persistent. Document warming is bounded and scoped to the activation.
Development diagnostics report timings and counts without plugin payloads.

Linux verification covered the desktop build, Go and SDK tests, all six plugin
packages, frontend checks and 486 tests, 97 IDE tests, 16 Chromium scenarios and
the isolated IDE package. The X11 host used the compiled frontend in temporary
light and dark profiles. Keyboard navigation exercised the activity bar and AI.
Sampled dark sidebar frames showed no full white flash. A Chromium run with the
packaged Contacts frontend verified restoration of scroll and reuse of the document.
The browser suite still emitted ResizeObserver loop warnings. The Vite-backed
native run failed to import a module, so native acceptance used the built assets.

### Follow-up on resize notifications and Vite startup

The file editor schedules Monaco layout on the next animation frame and cancels
pending work on teardown. Full Workbench browser tests capture window-level
ResizeObserver errors during mode and panel changes. All 16 Chromium scenarios
passed without observer loops. IDE and frontend checks, 97 IDE tests, 486 frontend
tests and localization validation passed.

The Linux X11 development binary reached Workbench readiness with a separately
started Vite server on both warm and forced cold starts using temporary profiles.
The cold start included six packaged plugins. The previous module import failure
did not recur. The full Wails dev launcher remains unverified.

## PANEL01–PANEL12 — Shared Workbench surfaces

The Desktop and standalone hosts share registration keys, primary container
retention, pane visibility and guarded eviction. Panel bodies keep mount order
independent of tab order and own their toolbar targets. The panel reuses sidebar
action and refresh controls, the contribution loader and the existing layout
and selection preferences. Secondary plugin views honor declared retention.
See [Surface lifetime](../../WORKBENCH.md#surface-lifetime).

The existing opt-in move between sidebars remains available. Moving to or from
the bottom panel is deferred. Its provider props and toolbar ownership differ,
and changing a sandboxed iframe's parent reloads the document. Safe relocation
requires an explicit state handoff or a stable shared mounting point.

Linux checks passed for the IDE and frontend, 99 IDE tests, 486 frontend tests,
18 Chromium scenarios, localization, Go plugin host tests, the IDE build and
isolated package acceptance. A narrow-window rerun exercised overflow selection.
The X11 development binary reached readiness through Vite with a temporary
profile and six plugin packages. Native frame-by-frame checks and CPU and
memory comparisons remain open.

## Current handoff — IDE25 consolidation and release hardening

Baseline: `acf56bf8` on `dev`, refreshed before editing with a clean tree.
IDE04–IDE24 implementations remain in place; this increment addresses their
remaining file-host adapters without changing plugin permissions or Android.

| Stage | Result |
| --- | --- |
| IDE25a | ContributionRegistry owns activities, views, panels and status items for both hosts. File-host APIs retain aliases, callbacks and lifetime handles; they no longer own an activity catalog. Owner-checked updates replace providers/metadata reactively while retaining registration disposers. `extensions.views` is a read-only projection; view APIs update the live registry. |
| IDE25b | File-host Sidebar and AuxiliaryBar compose SidebarPart/ViewPane, including Explorer, Search and Settings providers. ActivityBar uses the canonical renderer and shared sidebar projection. Removed the separate ActivityBarItem renderer and auxiliary select. Runtime navigation actions retain owner-checked dispatch; view order, collapse and relocation use existing preferences/helpers. |
| IDE25c | LayoutRuntime owns shell geometry, visibility, modes, presets and panel maximization. EditorManager owns nested group geometry and direction. Removed the obsolete flat editor-size map and imperative PaneForge resize helper. Public resize APIs update the logical models, including before mounting; saved nested topology wins over the obsolete direction hint. |
| IDE25d | Milo imports shell composition and runtime creation through canonical barrels. Extension exports are explicit; the unused ActivityBarItem export is removed. File-host APIs and frozen mobile adapters remain. No dependency, packaging scheme, PaneForge or Monaco version changes. |
| IDE25e | Confirmed Explorer uses InteractiveTree and Pages/Drive/Mail already share TreeView, keyboard, rename, reveal, pagination and drag helpers. No additional common mechanism justified a domain-tree rewrite or virtualization. |
| IDE25f | Added regression coverage for direct runtime contributions in standalone, provider/title/order updates, retained owner disposal, shared sidebar navigation, activity overrides, unmounted resize, nested persistence/maximization and two-instance isolation. Panel entries retain canonical identity when another contribution changes, preserving mounted drafts. |

Additional repairs: the file-host presentation translator now forwards formatting
arguments to shared chrome; primary activity clicks emit one event. Direct owner
removal reconciles file-host selection. Runtime panel providers receive visibility
and toolbar props, and status providers render without file-only metadata filtering.
Flushing while Focus or Zen is active preserves the durable sidebar and panel sizes.

Implementation: `4b85a0da` (consolidation), `94501814` (transient layout flush).
Public file-host IDs remain presentation aliases;
registrations and actions retain validated canonical owner namespaces. Existing
layout/profile/session keys and validation are preserved; no saved data is deleted.

Verification:

- `task linux:verify` and `task ide:verify` passed on `94501814`, including IDE
  and frontend checks, 97 IDE unit tests, 16 Chromium tests, the standalone
  build and isolated IDE/UI/View tarball acceptance. The Linux native build and
  quick DEB/tar.gz package verification also passed.
  [Linux CI](https://github.com/pavlith/milo/actions/runs/52281117247)
- Local checks passed for all 465 frontend tests and localization. Final spot
  checks passed for all 97 IDE unit tests and 24 package boundary and presentation
  tests. The workspace dependency graph is acyclic. The IDE static value-import
  scan found only the existing recursive layout renderer self-import.

Objective limits: the local GNOME/Wayland session lacks GTK 3/WebKitGTK development
packages (`pkg-config` cannot resolve them), so interactive native WebKitGTK acceptance
was not performed. Physical contrast and real plugin/AI accounts require manual
acceptance. Existing Monaco page-global theme coordination and the shipped PaneForge
patch remain. Android stays frozen. Nothing was published to npm or a public release.

## IDE04–IDE15 acceptance baseline

Baseline: `74c97d46` on `dev`; the branch was refreshed with no parallel changes.
The baseline had already converged text editors, extensions and command dispatch
onto the universal runtime, added lazy Monaco/workers, persisted view state,
presets and Zen/Focus Mode, adopted UI EditorTabs in Milo and ThemeRegistry in
its actual platform composition. Those implementations were retained.

| Stages | Implementation status |
| --- | --- |
| IDE04–IDE05 | Implemented: shared UI/View composites, EditorTabs/EditorToolbar, themes and scoped styles; native visual acceptance remains. |
| IDE06–IDE07 | Implemented: existing nested topology, sessions, view state, measured layout, presets and focus restoration. |
| IDE08–IDE10 | Implemented: one runtime graph, owner-checked dispatch/contributions, canonical keybindings and concrete browser/memory/Milo adapters. |
| IDE11–IDE12 | Implemented: lazy Monaco/workers/models, disposal, EN/RU captions and browser keyboard/focus acceptance. |
| IDE13–IDE14 | Implemented: compiled package acceptance, Linux CI integration and Milo desktop consuming IDE directly. |
| IDE15 | Implemented; complete Linux CI and independent package acceptance passed. Interactive acceptance limits below. |

This increment:

- Removed the unused mutable menu facade and its pre-release `menuBar` API.
  Built-in file menus are presentation metadata; integrations register menus on
  `api.runtime.contributions.menus`. Commands dispatch through the same ActionRegistry.
  Both shells render runtime menu contributions with the same AppMenu component.
  The text host resolves contributed shortcuts through the canonical resolver and
  reports real editor/split/overlay context keys. Canonical listed actions also
  appear in the standalone Command Palette, including localized titles; stale
  replaced registrations cannot dispatch. Menu-hidden extension commands remain
  palette-visible. Generic chord bindings now live
  in `src/runtime/actions`; no runtime imports
  frontend, native bindings, domain plugins or Workbench implementation.
- Browser workspace persistence is a public provider adapter. Hosts can supply
  preferences; absent storage gives each shell isolated memory preferences.
  The shell no longer accesses ambient localStorage. Browser namespaces are
  configurable, with the old default key preserved. Invalid workspace data fails
  before writes; failed writes retain the saved baseline. Saved snapshots retain
  no live document references, including after reload, so structural operations
  cannot accidentally persist unsaved text.
- Restored groups receive initial focus only if another surface has not taken it.
  Monaco takes focus from its own shell container when ready. Focus lookup is
  scoped to a runtime instance, including when two hosts restore identical tab IDs;
  the shared tab wrapper no longer creates duplicate document IDs.
- Published exports point to svelte-package ESM and declarations, with normalized
  relative module specifiers and a stylesheet declaration. Workspace exports
  remain source-based for development. Demo entrypoints and tests are excluded
  from the tarball. The isolated smoke now imports the compiled runtime in Node,
  checks an external Svelte/TypeScript consumer, applies the shipped PaneForge
  patch, builds the full styled shell and opens Monaco, commands and Settings.
- Fixed Node strip-only parameter properties in shared Lifetime, ThemeRegistry
  and plain TypeScript facade helpers. Fixed the package export test's incorrect
  assumption that the shipped patch must live under src. EditorTabs keyboard
  navigation passed locally; coverage now includes Home/End and wraparound.
- Remaining hardcoded search/diagnostic/settings labels now have EN/RU entries.
  LICENSE/NOTICE and the existing per-asset license inventory ship in the package;
  README documents standalone installation and the portable patch policy.

Verification: [Linux CI 50297326203](https://github.com/pavlith/milo/actions/runs/50297326203)
passed for code commit `5cc68212`: complete `task linux:verify`, native build and
binding drift, `task ide:verify` (82 unit tests, isolated tarball shell acceptance,
12 browser tests), Linux DEB/tar packaging and quick package verification, with
artifacts uploaded. All 465 frontend tests and frontend check/build passed.
Localization and documentation validation and `git diff --check` passed locally.
Local verification used one initial `ide:verify` attempt, then only affected
checks while correcting failures; the complete task passed in the final CI run.

CI also exposed two baseline Calendar defects. Its two unsupported `calendar`
icons now use the allowlisted `table` grid icon, and its isolated Surface supplies
the required loading/error snippets using existing localized dictionaries and
shared components. The targeted first-party manifest Go test and isolated Calendar
check/build/bundle passed. No backend or security contract was changed.

Objective limits: PaneForge 1.0.2 consumers must apply the supplied patch using
their package manager; no install script mutates their dependencies. Monaco keeps
its explicit page-global theme policy and large lazy chunks. Browser acceptance
uses Chromium; interactive Linux/WebKitGTK, real plugin/AI workflows and physical
contrast review are not substituted by the automated build. Android stays frozen.
No Go/backend code or dependency versions were changed. The only plugin repairs
are Calendar's CI-required manifest icons and Surface loading/error snippets;
plugin and security contracts are unchanged.

## Implementation history

The entries below describe earlier increments; the current handoff supersedes
those historical remaining-work lists.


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

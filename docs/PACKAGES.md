# Shared frontend packages

Milo uses a single pnpm workspace. The reusable UI, Theme, View, Data Contract and IDE packages have publishable manifests. Application/adapters remain private. Code is MIT-licensed, except the Huly-derived EPL-2.0 portions of the unified editor package. The plugin API lives in `sdk/typescript`. The SDK exposes `@milo-platform/plugin-ui/view` for standard collection UI with no Workbench dependency.

| Package | Source structure | Public entrypoints |
| --- | --- | --- |
| `@milo-platform/theme` | `src/tokens/` for colors, foundations and density, `src/styles/` for Tailwind mappings and the plugin document, `src/appearance.ts` for the appearance contract | `styles.css`, `tokens.css`, `plugin.css`, `appearance` |
| `@milo-platform/ui` | `src/components/<name>/`, `src/composites/` for actions, breadcrumbs, forms, section, settings and toolbar, `src/feedback/`, `src/styles/` and `src/internal/` | Functional component subpaths such as `button`, `search-input`, `dialog`, `toolbar`, `action-menu`, `confirm-dialog`, `form-field`, `settings`, `section`, `breadcrumbs`, `sidebar/navigation` and feedback entrypoints. Styles use `controls.css`, `workspace.css`, `settings.css` and `tailwind.css`. Standalone plugins use the canonical combined `plugin.css` entrypoint. |
| `@milo-platform/view` | `src/collections/` for list, table, tree and board, plus `filters/`, `presentation/`, `layout/`, `state/`, `feedback/` and `utils/` | `list`, `table`, `tree`, `board`, `selection-toolbar`, `filters`, `presentation`, `layout` (including `CollectionView` and `MasterDetail`), `page-status`, `pagination` and focused helpers for filtering, grouping, sorting, selection, presenters and dates |
| `@milo-platform/editor` | Document transport, adapter lifecycle, block identities, Svelte rich-text component, Tiptap extensions and schema checks | `document`, `blocks`, `rich-text`, `schema`, `slash-commands` (MIT and EPL-2.0 portions) |
| `@pavlith/ide` | `src/runtime/` owns the host-neutral registry graph, universal editor sessions, commands, menus, search and workspace topology; `src/desktop/` and `src/shared/` own desktop presentation. `src/lib/` adapts file workspaces and Monaco to the shared runtime and shell. | `@pavlith/ide`, `shell`, `runtime`, `appearance`, `layout/runtime`, and focused subpaths listed in the package manifest |
| `@milo-platform/workbench` | Milo adapter exports for the IDE runtime and shared presentation; frozen `src/mobile/` implementation | Runtime subpaths and the mobile entrypoints remain; desktop consumers use IDE directly. |

Put new package sources under `src/` in kebab-case files and directories. Use PascalCase for component exports and `.svelte.ts` for modules with runes. Place types and styles with the implementation when they serve one component. Add a functional subpath to `package.json` when a caller needs one. Compose related parts via named exports or a namespace import, for example `Dialog.Root` and `Dialog.Content`. The package manifests define the public surface. Use relative imports within a package and declared `workspace:*` dependencies across packages. Shared external versions use `catalog:` in each consumer manifest, with versions pinned in `pnpm-workspace.yaml`. Libraries declare their Svelte peer range separately.

```ts
import { Button } from "@milo-platform/ui/button";
import { Input } from "@milo-platform/ui/input";
import { SearchInput } from "@milo-platform/ui/search-input";
import { Toolbar } from "@milo-platform/ui/toolbar";
import { FormField } from "@milo-platform/ui/form-field";
import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
import { ListView, ListItem } from "@milo-platform/view/list";
import { DataTable } from "@milo-platform/view/table";
import { TreeView } from "@milo-platform/view/tree";
import { FilterBar } from "@milo-platform/view/filters";
import { paged } from "@milo-platform/view/pagination";
```

View owns collection structure and generic state. Loaders own their queries and receive an abort signal from `paged`, which ignores replaced requests. Lists, tables and disclosure branches preserve keyed identity and native HTML semantics. Callers provide row actions, cards and columns. ObjectPresenter uses a caller-owned typed catalog. Object editing delegates to the existing owner-scoped Workbench EditorRegistry and EditorManager after host authorization. PageStatus uses UI feedback components and distinguishes refresh and append failures. The selection toolbar and state helpers share stable keys and caller-defined bounds. See [Design system](DESIGN_SYSTEM.md#shared-compositions-and-views) for the UI04 interaction contracts.

Shared packages and the SDK receive host capabilities through explicit contracts. Host composition roots own native bindings, translations, platform selection and registration. Tests check declared imports, dependency cycles, literal lazy imports and the boundary between the Workbench, packages, SDK and plugins.

`@milo-platform/ui/audio` exports AudioPlayer, AudioRecorder, AudioWaveform, AudioLevel and AudioDeviceSelect. The recorder component renders controls and receives recording state and callbacks. The browser device adapter, AudioWorklet, transport, configuration and recording buffers belong to the desktop frontend. `@milo-platform/ui/ai` exports the VoiceButton and VoiceSession presentation consumed by the existing composer.

## Plugin maintenance

Desktop plugin iframes bundle their theme and canonical control styles independently. Android trusted bundles inherit the host document and load domain styles with their adapters. The TypeScript SDK keeps API v1, its surface and bridge under the package name `@milo-platform/plugin-ui`. Plugin controls and styles are imported directly from the canonical UI and theme packages; the SDK retains its host-connected Surface and collection facade. See the [design system](DESIGN_SYSTEM.md) and [plugin contract](PLUGINS.md).

Mail, Contacts, Drive, My Tasks, Documents and Calendar keep their backend, manifests, dictionaries, domain UI, isolated entrypoints and trusted adapters in their own plugin directories. The six plugins share the build and packaging scripts under `build/plugins/`. Each package carries the Milo license and applicable notices. The Core retains Slicer attribution and the shared shadcn components retain their MIT notice. [Third-party notices](../build/linux/NOTICES.md)

### First-party plugin layout

The first-party plugins use the common packaging and locale layout. Documents keeps its Linux UI in its own frontend.

- `manifest.json`: plugin identity, entrypoints, capabilities and contributions.
- `locale/`: English and Russian dictionaries.
- `shared/`: domain contracts, client, state, presenters, reusable Svelte surfaces and domain CSS, independent of the host and platform.
- `frontend/`: isolated plugin entrypoint, bridge composition and independent build.
- `mobile/`: trusted Android adapters and navigation/connection composition. Reuse shared domain surfaces rather than duplicating editors.
- Backend and packaging retain their existing service and build contracts.

The package boundary tests enforce the common frontend build, SDK dependencies, manifests and locale layout. Avoid moving working sources solely to introduce another directory hierarchy. Extract additional domain subdirectories when their responsibility and import boundaries justify it.

Mail's shared composer uses FormField, Toolbar and feedback; the shared message reader uses Toolbar and FormField. Desktop and Android retain their own connection and navigation adapters, using the canonical feedback components.

Contacts and Mail use `ObjectSearchBox` for asynchronous pickers. It composes the canonical `SearchInput` when given a localized `clearLabel` and passes an abort signal to caller-owned queries. Contacts shares its editing, comparison and directory views across platforms. Desktop navigation uses `NavigationItem` and Workbench resource tabs, while the Android destination uses touch filters and action sheets.

Stage A covers the shared theme, collections, selection, filtering, view options, navigation and typed presentation. Rich editing now has a separate foundation in the editor package; media, calendar, kanban and gantt can become separate packages when their consumers need them. The current task board lives in `@milo-platform/view/board`. [Stage A audit](stages/plugins/contact.md)

`@milo-platform/view/tree` also exports `InteractiveTree`, `TreeNode` and `TreeKey` for interactive resource hierarchies. It composes TreeView with keyboard navigation, range selection, reveal, inline rename, cancellable lazy loading and scoped internal drop placement. Callers own data mutations, persistence, remote pagination and external resource transfers. [IDE consolidation](stages/desktop/ide.md)

`@milo-platform/ui/toolbar` exports `ActionBar` and `ActionBarItem` alongside Toolbar. Toolbar enables action navigation with `keyboard` and accepts `orientation`. `@milo-platform/ui/command` exports the generic `CommandPicker`; hosts provide filtered items, stable keys, localized labels and selection callbacks.

`@milo-platform/ui/editor-tabs` exports `EditorTabs` and `EditorToolbar`. Hosts provide stable item keys, localized labels, content and tab-menu snippets, and selection/close/drag callbacks. The composition retains a single content region across tab selection; editor/session state remains caller-owned. IDE no longer exports its unused List/Item adapters; use View ListView/ListItem or UI CommandPicker.

`@milo-platform/theme/registry` exports `ThemeRegistry`, `ThemeDescriptor` and `ThemeLoader`. Registrations return owner disposers; `load` deduplicates requests and rejects stale completions after removal/update. IDE contributes synchronous metadata and lazy JSON loaders through this shared catalog. A host may inject an empty reactive Map; Theme itself has no Svelte or Monaco dependency.

IDE user themes use the host-supplied `Workspace.themeStorage` contract for versioned snapshots and atomic saving. Settings composes View lists and shared controls; theme data stays independent of Wails/native bindings. [Import, persistence and verification](stages/desktop/ide.md#user-theme-import-and-persistence)

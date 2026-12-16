# Desktop Workbench refinement

[Roadmap](../../ROADMAP.md)

## Acceptance criteria

| Stage | Scope | Required acceptance |
| --- | --- | --- |
| 10.2 | Workbench UX and editor optimization | Editor group lifecycle, toolbar, merge/maximize, MRU, tab navigation and native regression checks |
| 10.3.1 | Design system and UI responsiveness | Shared light/dark tokens, compact Workbench dimensions, immediate controls, 200 ms tooltips and focused X11 visual check |
| 10.3.2 | Header, Activity Bar and layout management | Responsive Header overflow, durable activity selection, shared layout actions and temporary Focus Mode |
| 10.3.3 | Bottom Panel, Output, Tasks and Status Bar | Transient panel maximization, durable tab selection, scroll-aware Output, task filters and cancellation, and compact Status Bar controls |
| 10.3.4 | Settings, Plugins and Notification Center | Remembered Settings categories, guarded local plugin management, and inbox filters with Do Not Disturb |
| 10.3.5 | Command Center and keyboard navigation | Fuzzy search, ranked commands, bounded recents, shortcut reference and visible-region navigation |

## Stage 10.2 implementation — verification pending

The Workbench now has explicit split/close controls, group merge, transient maximization, automatic collapse of emptied groups, and MRU navigation. Tab scrolling, middle-click close, the open-tab menu, content-area drops and split reset improve interaction. Workspace restoration drops empty secondary groups. Search avoids duplicate editor choices; editor session creation occurs when the renderer is rendered instead of when its loader resolves.

Regression tests cover group close/move/merge, persistence, MRU, maximization and closing an empty split through the action registry. These tests have been added but not executed in the connector-only editing environment. Run `task check`, `task test`, `task build` and a focused native X11 smoke with Hello World before marking the stage completed. Verify the PaneForge split sizing, focus, maximize/restore, and drag/drop behavior in particular. Plugin UI API v1 remains transient on tab switching; no iframe cache, new dependency or SDK change has been introduced.


## Stage 10.3.1 verification

The Workbench uses shared light and dark tokens, compact desktop dimensions, immediate menu and dialog feedback, and visible keyboard focus. Workbench tooltips use a 200 ms delay. Native title hints use webview timing. Indeterminate progress respects reduced motion. [Workbench UI standards](../../WORKBENCH.md#ui-standards)

| Check | Result |
| --- | --- |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task build` | Built the Linux amd64 production binary at `bin/milo`. |
| Focused native X11 check | Reviewed light and dark screenshots under Xvfb. Verified the 36/44/32/24 px dimensions for the Header, Activity Bar, editor tab strips and Status Bar, plus 16 px toolbar icons, 20 px activity icons and 13 px main text. Checked keyboard focus, delayed tooltip display, immediate editor menu and Settings dialog display, and theme switching. |
| Token contrast | Checked representative text, selection, button, input and focus color pairs in both palettes. |

Comprehensive testing and performance measurements are deferred to Stage 10.3.6.


## Stage 10.3.2 verification

The Header uses contribution overflow and a Customize Layout menu. Activity selection persists independently of PaneForge geometry and resumes when the owner’s contribution returns. Focus Mode hides auxiliary panes without writing their temporary visibility to storage. Reset Layout reapplies the configured pane defaults. [Workbench behavior](../../WORKBENCH.md#paneforge-integration)

| Check | Result |
| --- | --- |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task test` | All 49 frontend tests and all Go packages passed. The focused tests cover activity preference recovery, pane visibility and size restoration, and shortcut context and owner isolation. |
| `task build` | Built the Linux amd64 production binary at `bin/milo`. |
| Focused native X11 check | A temporary fixture added two activities, a Secondary Sidebar view and four Header Actions. At 720 px the Header fit, all four actions were available from overflow, and Customize Layout showed the shortcuts. Verified activity toggling, reactivation, selection cleanup on uninstall, pane resizing, the three shortcuts, Focus Mode restoration without storage writes, and Reset Layout. |

Comprehensive native testing and performance measurements are deferred to Stage 10.3.6.


## Stage 10.3.3 verification

The Bottom Panel saves its selected contribution and owner, restores the normal PaneForge height after maximization, and retains mounted panel state. Output follows logs only when the viewer is at the bottom. Tasks filters Go snapshots by status and serializes cancellation requests per run. The Status Bar stays 24 px high and keeps task and notification controls available alongside scrollable contributed items. [Workbench behavior](../../WORKBENCH.md#bottom-panel-and-status-bar)

| Check | Result |
| --- | --- |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task test` | All 55 frontend tests and all Go packages passed. The focused tests cover owner-aware panel restoration, maximization and Focus Mode, Output scroll tracking and field serialization, and task cancellation acknowledgement. |
| `task build` | Built the Linux amd64 production binary at `bin/milo`. |
| Focused native X11 check | Verified panel height restoration, divider reset, Ctrl+J, Focus Mode without geometry writes, toolbar switching, retained task filters, and Output pause and resume. A temporary plugin fixture verified overflow navigation, frame retention across panel closure, fallback on deactivation, preference restoration on reactivation and cleanup on uninstall. |

Comprehensive native testing, performance measurements, and further polling and virtualization work are deferred to Stage 10.3.6.


## Stage 10.3.4 verification

Settings retains the last category and applies committed preferences through the Go projection. The Plugins dialog supports native directory selection, a manual path, and serialized owner operations. The Notification Center filters the inbox and shares the notification-toasts preference with Settings. API v1 and Core 0.0.1 remain in use. [Workbench behavior](../../WORKBENCH.md#system-modules)

| Check | Result |
| --- | --- |
| `task check` | The initial run caught a Svelte name collision. After correction, `task frontend:check` reported zero errors and warnings, and `task go:vet` passed. |
| `task test` | All 62 frontend tests and all Go packages passed. The added coverage exercises category persistence and highlighting, owner operation guards, stale refresh results, notification filters, and toast suppression and deduplication. |
| `task build` | Built the Linux amd64 executable and rebuilt it after correcting stale command availability when a dialog closed. |
| Focused Chromium check | With simulated Wails responses, verified highlighted search, category restoration, immediate theme changes, the shared Do Not Disturb setting, toast dismissal, continued inbox delivery, severity filtering, and the directory chooser request and returned path. |

Comprehensive native testing and performance measurements are deferred to Stage 10.3.6.


## Stage 10.3.5 implementation — verification pending

The existing fuzzy matcher, bounded owner-scoped command history and function-key binding model are integrated into the Workbench. Built-in providers rank matches; plugin providers retain their own search semantics and cancellation. The Command Center highlights matches, groups commands and remembers successful listed argument-free invocations from the center. Type `?` in Search or select Keyboard Shortcuts in the Command Palette for a read-only searchable reference. Ctrl+1/2 focuses an existing editor group, restoring a maximized Bottom Panel if necessary. F6/Shift+F6 cycles available host regions, including the focused editor group, without opening hidden panes. Host keyboard shortcuts do not cross the isolated plugin iframe boundary.

Focused regression tests cover fuzzy matching, history, function keys, region order, live context revalidation and owner-aware result deduplication. The connector editing environment cannot run the repository's pinned Go/Node/pnpm/Wails toolchain or native smoke tests. Run `task check`, `task test`, `task build` and focused native X11 checks of keyboard navigation, Command Center and repeated Settings opening before marking this stage completed. Comprehensive Wayland and performance verification remain in Stage 10.3.6.

## Workbench UI consolidation

The audit baseline is `3720c0b` on `dev`. It includes the Contacts directory and navigation changes after `90df568`. The UI01–UI08 implementation already provides theme and density tokens, shared primitives, Toolbar, SearchInput, FormField, ActionMenu, selection and pagination, master/detail, named presenters and a dev-only playground. UI08 has historical contrast and size coverage. Current native acceptance is tracked below.

VS Code informed the distinction between shell layout, container, pane and contribution metadata, and the use of contextual actions. Huly informed keeping object presentation, collection state and domain queries independently composable. The implementation uses Milo’s Svelte components, shadcn-svelte patterns and semantic tokens. [VS Code views](https://github.com/microsoft/vscode/blob/main/src/vs/workbench/common/views.ts) · [VS Code view panes](https://code.visualstudio.com/api/ux-guidelines/views) · [VS Code theme roles](https://code.visualstudio.com/api/references/theme-color) · [Huly view contracts](https://github.com/hcengineering/platform/tree/main/plugins/view) · [shadcn-svelte](https://www.shadcn-svelte.com/docs/components)

| Stage | Baseline and current implementation | Remaining acceptance or implementation |
| --- | --- | --- |
| WUI01 | Owner-scoped ContributionRegistry already covered action, menu, editor and view lifetime. Views now have a discriminated descriptor, read-only registry and sidebar context projection. | Define typed host data providers where real plugins require them. |
| WUI02 | Duplicated sidebar composition replaced by SidebarPart and ViewPane with lazy first mount, persisted collapse and single-view headers. | X11 smoke covered Primary Sidebar with all four native plugins. Verify native Secondary Sidebar, multiple panes, contextual disposal and persisted widths on restart. |
| WUI03 | Navigation and custom descriptors share the sidebar model. Existing typed tree, list, table, board, filtering and pagination render inside plugin surfaces. | Define host-rendered variants as concrete consumers emerge. Verify keyboard and multi-selection behavior across real workspaces. |
| WUI04 | Existing semantic light/dark palette and density retained. New chrome uses the common controls and tokens. Removed outdated Carbon references. | Audit residual plugin CSS by rendered variant and viewport. |
| WUI05 | Existing ActionRegistry, MenuRegistry, Toolbar and SearchInput retained. Object pickers use cancellable queries, arrow navigation and Escape focus return. | Audit presentation metadata and contextual actions across palette, headers, menus and collections. |
| WUI06 | SDK CollectionView composes collection feedback, body and pagination in all four plugins. MasterDetail and Board remain available. | Refine workspace headers and toolbar groups based on real tasks. Calendar remains a future direction. |
| WUI07 | Existing editors use FormField and EditorManager sessions. ObjectPresenter is demonstrated in the playground. | Consolidate remaining object rows, inspector sections and async form action layouts. |
| WUI08 | Layout delegates both sidebars to SidebarPart. Existing header, Activity Bar, editor, panel and status components already have separate ownership. | Verify native focus, visibility and teardown for all parts. |
| WUI09 | Mail and Contacts use the common sidebar and collection paths. Contacts sidebar search filters groups, and directory search filters records. | Exercise Unified Inbox, IMAP sync, composer, contact and organization editing, and bulk operations natively. |
| WUI10 | Drive and My Tasks use CollectionView with existing table, list and board renderers. Drive’s folder picker uses the shared clear and retry interactions. Both sidebars use NavigationItem and reflect the active resource. | Exercise transfers, versions, task editing, grouping and sorting natively. |
| WUI11 | Existing pane geometry, focus mode and reset retained. View collapse is saved separately by ID. | Implement persisted order and capability-based placement, including deactivated and removed views. |
| WUI12 | Real sidebar, tree, collection and presenter examples in the dev-only playground. CollectionView is exported from the SDK. | Add remaining form/editor/inspector examples and review unused exports after migrations. |

Android work is frozen. Linux and the default diff-driven checks exclude Android builds and tests. The Android workflow keeps manual dispatch.

### Native regression scenarios

1. At narrow and wide window sizes, activate Mail and Contacts. Verify Primary Sidebar headers, refresh, long account/group names, independent group and directory search, and focus visibility. Open a contribution in Secondary Sidebar, use its keyboard-accessible close action, then test F6 region traversal.
2. Resize both sidebars, toggle Focus Mode, restart Milo and run Reset Layout. Compare restored widths and pane disclosures. Deactivate and reactivate a plugin and verify that editor dirty-close protection precedes removal of the owner’s views.
3. In Mail, open Unified Inbox and a remote folder. Search and filter, select a page, mark messages, open a message and save or send a draft in a test mailbox. In Contacts, switch table/list, edit a person and an organization, and assign and remove groups via bulk selection.
4. In Drive, navigate the breadcrumb, filter, switch list/table, move a file through the picker with the keyboard and inspect its versions. In My Tasks, change priority/status and toggle list/board with multiple pages.
5. Split the editor, exercise preview and dirty tabs, and close each group via keyboard and toolbar. Repeat with Light and Dark appearance and confirm overflow actions remain reachable.


### Verification of this increment

- `task linux:verify` passed on Linux amd64. It ran localization, 178 frontend tests, TypeScript and Svelte validation, Go checks, SDK checks, desktop resource tests, production build, four plugin package builds and binding drift verification.
- After the native test found a single-view iframe height regression, `task build`, `task frontend:check` and all 178 desktop frontend tests passed again with the fix. Drive and My Tasks passed targeted package builds after the sidebar navigation update.
- Chromium exercised the development playground with both sidebar locations, one merged header, pane keyboard disclosure and focus-visible, lazy component loading, navigation dispatch, search clearing and focus recovery, and a 320 px preview with the dark comfortable appearance.
- Native X11 under Xvfb exercised plugin installation and activation in an isolated profile, all four Primary Sidebars, the empty Contacts, Drive and My Tasks workspaces, the Mail composer without a configured account, editor split and close, and a narrow window with the layout menu. Contacts group controls and Mail draft navigation remained visible after the single-view height fix.
- Fresh production frontend builds on the same Linux toolchain used 111 assets each. Compared with `3720c0b`, raw size changed from 1,208,480 to 1,212,853 bytes (+0.36%), and gzip size from 385,379 to 387,028 bytes (+0.43%). Runtime latency, memory and Wayland behavior remain unmeasured.
- Android CI workflow syntax and instruction links were validated. Android builds, tests and CI were excluded.

### Continuation

Start in `pkgs/workbench/src/desktop/components/sidebar-views.ts` with persisted ordering and a capability-aware placement model (WUI11). Keep order and location keyed by view ID, validate both against the live contribution graph, and exercise owner removal and reset with the multi-pane playground. Add keyboard-accessible move commands once projection and restoration have coverage. Continue WUI03 with a concrete standard renderer contribution and its SDK/runtime validation, then address WUI05 and WUI07 with real plugin consumers. Use the native scenarios above for populated workspaces, dirty close, plugin deactivation, IMAP/SMTP with a test account, and Wayland. The full WUI Definition of Done remains open.

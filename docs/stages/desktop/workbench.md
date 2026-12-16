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

The Header uses contribution overflow and direct pane toggle buttons (previously a Customize Layout menu). Activity selection persists independently of PaneForge geometry and resumes when the owner’s contribution returns. Focus Mode hides auxiliary panes without writing their temporary visibility to storage. Reset Layout reapplies the configured pane defaults. [Workbench behavior](../../WORKBENCH.md#paneforge-integration)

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

Output, Tasks and Drive Transfers now share the DataTable panel variant. The frontend check and 384 tests passed, along with Drive verification and localization validation. A GTK4/WebKit fixture with mock data verified shared table typography and heading heights in both desktop densities, Output follow mode on opening, and checkbox alignment and selection in a wrapped log row. End-to-end verification with a live Drive account remains pending.


## Stage 10.3.4 verification

Settings retains the last category and applies committed preferences through the Go projection. The Plugins dialog supports native directory selection, a manual path, and serialized owner operations. The Notification Center filters the inbox and shares the notification-toasts preference with Settings. API v1 and Core 0.0.1 remain in use. [Workbench behavior](../../WORKBENCH.md#system-modules)

| Check | Result |
| --- | --- |
| `task check` | The initial run caught a Svelte name collision. After correction, `task frontend:check` reported zero errors and warnings, and `task go:vet` passed. |
| `task test` | All 62 frontend tests and all Go packages passed. The added coverage exercises category persistence and highlighting, owner operation guards, stale refresh results, notification filters, and toast suppression and deduplication. |
| `task build` | Built the Linux amd64 executable and rebuilt it after correcting stale command availability when a dialog closed. |
| Focused Chromium check | With simulated Wails responses, verified highlighted search, category restoration, immediate theme changes, the shared Do Not Disturb setting, toast dismissal, continued inbox delivery, severity filtering, and the directory chooser request and returned path. |

The refreshed Notification Center uses the shared panel controls and a scrollable notification list. The frontend check, 384 tests and localization validation passed. A GTK4/WebKit fixture at 360×340 with mock data verified the pinned bell and unread counter, popover bounds, list scrolling, filters, Do Not Disturb, and individual and bulk inbox actions.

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
| WUI03 | Drive declares two host-rendered navigation items that reference its owned editor action. Selection follows the focused editor resource. Existing typed tree, list, table, board, filtering and pagination render inside plugin surfaces. | Add further host-rendered variants where real contributions need them. Verify multi-selection across populated workspaces. |
| WUI04 | Existing semantic light/dark palette and density retained. New chrome uses the common controls and tokens. Removed outdated Carbon references. | Audit residual plugin CSS by rendered variant and viewport. |
| WUI05 | Existing ActionRegistry, MenuRegistry, Toolbar and SearchInput retained. Object pickers use cancellable queries, arrow navigation and Escape focus return. | Audit presentation metadata and contextual actions across palette, headers, menus and collections. |
| WUI06 | SDK CollectionView composes collection feedback, body and pagination in all four plugins. MasterDetail and Board remain available. | Refine workspace headers and toolbar groups based on real tasks. Calendar remains a future direction. |
| WUI07 | Existing editors use FormField and EditorManager sessions. ObjectPresenter is demonstrated in the playground. | Consolidate remaining object rows, inspector sections and async form action layouts. |
| WUI08 | Layout delegates both sidebars to SidebarPart. Existing header, Activity Bar, editor, panel and status components already have separate ownership. | Verify native focus, visibility and teardown for all parts. |
| WUI09 | Contacts, Mail, My Tasks and Drive use the shared Primary Sidebar navigation and header controls. The desktop Svelte and TypeScript checks passed for Workbench and all four plugin frontends. | Verify Primary Sidebar interactions in the native Linux app. |
| WUI10 | Drive and My Tasks use CollectionView with existing table, list and board renderers. Drive’s folder picker uses the shared clear and retry interactions. Drive declares its navigation in the manifest, while My Tasks uses NavigationItem in its movable sidebar. Both reflect the active resource. | Exercise transfers, versions, task editing, grouping and sorting natively. |
| WUI11 | View preferences persist collapse, order and opted-in movement between sidebars. The layout menu supports keyboard operation and restores focus after relocation. My Tasks opts in through the manifest. | X11 covered relocation in both directions, keyboard focus, reactivation after restart, persisted width and Reset Layout. Wayland remains outside this run. |
| WUI12 | Real sidebar, tree, collection and presenter examples in the dev-only playground. CollectionView is exported from the SDK. | Add remaining form/editor/inspector examples and review unused exports after migrations. |
| WUI13 | Contacts and Drive share table controls and saved preferences. All four desktop plugins use shared entity presentation and contextual inspectors. TypeScript checks passed for the SDK and Svelte checks passed for Workbench and all four plugin frontends. | Verify the new table, inspector and form interactions in native Linux. |

Android work is frozen. Linux and the default diff-driven checks exclude Android builds and tests. The Android workflow keeps manual dispatch.

### Native regression scenarios

1. At narrow and wide window sizes, activate Mail and Contacts. Verify Primary Sidebar headers, refresh, long account and group names, focus visibility and Contacts search in the Command Center. Open a contribution in Secondary Sidebar, use its keyboard-accessible close action, then test F6 region traversal.
2. Resize both sidebars, toggle Focus Mode, restart Milo and run Reset Layout. Compare restored widths and pane disclosures. Deactivate and reactivate a plugin and verify that editor dirty-close protection precedes removal of the owner’s views.
3. In Mail, open Unified Inbox and a remote folder. Search and filter, select a page, mark messages, open a message and save or send a draft in a test mailbox. In Contacts, switch table/list, edit a person and an organization, and assign and remove groups via bulk selection.
4. In Drive, navigate the breadcrumb, filter, switch list/table, move a file through the picker with the keyboard and inspect its versions. In My Tasks, change priority/status and toggle list/board with multiple pages.
5. Split the editor, exercise preview and dirty tabs, and close each group via keyboard and toolbar. Repeat with Light and Dark appearance and confirm overflow actions remain reachable.


### Verification of this increment

- `task linux:verify` passed on Linux amd64. It ran localization, 178 frontend tests, TypeScript and Svelte validation, Go checks, SDK checks, desktop resource tests, production build, four plugin package builds and binding drift verification.
- After the native test found a single-view iframe height regression, `task build`, `task frontend:check` and all 178 desktop frontend tests passed again with the fix. Drive and My Tasks passed targeted package builds after the sidebar navigation update.
- Chromium exercised the development playground with both sidebar locations, one merged header, pane keyboard disclosure and focus-visible, lazy component loading, navigation dispatch, search clearing and focus recovery, and a 320 px preview with the dark comfortable appearance.
- GTK4/WebKit with fixture views verified standalone Assistant presentation after the inspector became available, Activity Bar toggles retaining the original chat, switching to the inspector from the header, and restoring the selected secondary view after reload. The frontend check and 385 tests passed.
- Native X11 under Xvfb exercised plugin installation and activation in an isolated profile, all four Primary Sidebars, the empty Contacts, Drive and My Tasks workspaces, the Mail composer without a configured account, editor split and close, and a narrow window with the layout menu. Contacts group controls and Mail draft navigation remained visible after the single-view height fix.
- Fresh production frontend builds on the same Linux toolchain used 111 assets each. Compared with `3720c0b`, raw size changed from 1,208,480 to 1,212,853 bytes (+0.36%), and gzip size from 385,379 to 387,028 bytes (+0.43%). Runtime latency, memory and Wayland behavior remain unmeasured.
- Android CI workflow syntax and instruction links were validated. Android builds, tests and CI were excluded.

### WUI11 and host navigation verification

- `task linux:verify` passed again on Linux amd64 with 182 frontend tests, localization, SDK and plugin checks, the production build, all four plugin packages and binding drift verification. Manifest tests cover foreign actions, missing or oversized resources and invalid placement for movable and navigation views.
- Chromium exercised keyboard pane order, moving in both directions, focus restoration, persisted placement after reload and resetting to the original order in the existing playground.
- X11 under Xvfb exercised Drive navigation opening both editor resources and selecting the corresponding row. My Tasks moved to Secondary, opened its list there, and moved back with keyboard focus on the layout menu. Its Secondary placement and adjusted pane width survived restart and plugin reactivation. Both sidebars displayed together, and Reset Layout returned My Tasks to Primary.
- Production frontend assets now total 1,217,689 bytes raw and 388,362 bytes gzip across 111 files. That is +0.76% raw and +0.77% gzip from `3720c0b` in the same Linux toolchain. Wayland and runtime performance were outside this run. Android checks remain frozen.

### Continuation

Contacts and Drive now keep search and directory actions above their results across desktop layouts. Both use single-row activation for selection mode, show the bounded number of results that can be selected in one operation, and return focus when leaving the mode. Chromium exercised populated fixtures, keyboard selection, clear and exit focus, Contacts table/list and Drive table/list/grid, Drive search scope, and Russian layout at 320 CSS px. Localization, frontend and standalone Contacts/Drive checks passed, including assembly and validation of both Linux packages. The diff-driven check reports three bundled-plugin manifest failures in `services/plugins`, also reproduced at clean `7f75594c`. Native Linux interaction checks remain pending for this change.

Mail and My Tasks extend the same desktop toolbar and selection behavior and offer filter reset from empty results. My Tasks groups view commands in one popover and confirms deletion of a named saved view with the shared dialog. Chromium exercised mailbox and task fixtures, keyboard selection, selection caps, focus recovery, list/board switching, saved-view cancellation and failed-delete retry, and the Russian task layout at 320 CSS px. Frontend and standalone plugin checks and builds passed. The same three bundled-plugin tests remain failing. Native Linux interaction checks for these scenarios remain pending.

Desktop settings keep the selected plugin document mounted while searching and link results directly to plugin sections. Preference errors offer a retry near the affected control. Contacts and Drive confirm account disconnection, and My Tasks confirms project, status and label deletion. Mail, Contacts and Drive use the same account row, Drive and Contacts share column controls, and task save errors appear beside the editor actions. Chromium exercised settings search and draft retention, preference retries, keyboard column ordering, account management and disconnect retries, and task catalog and editor failure recovery with fixtures. Linux plugin packages were built and validated. The three existing `services/plugins` bundled manifest failures remain. Native Linux interaction checks with configured accounts are pending.

The host integration test exercises the My Tasks catalogs with lowercase, owner-scoped query IDs. Chromium verified 28 px panel filter controls and 24 px compact menu rows, keyboard access to Open Tab from the editor overflow, Mail's zero-width idle status, and shared notification source labels and read state. All four Linux plugin packages were rebuilt and verified.

Continue WUI05 in `pkgs/workbench/src/runtime/actions/registry.ts` and the desktop menu, palette and toolbar consumers. Align presentation and contextual visibility across these surfaces while keeping execution authorization in the registry. For WUI07, compare the save and discard controls in the Contacts and My Tasks editors and reuse the shared form and toolbar contracts. Expand WUI03 beyond navigation where a plugin has a concrete demand for a host-rendered view. Use the native scenarios above for populated workspaces, dirty close, plugin deactivation, IMAP/SMTP with a test account, and Wayland. The full WUI Definition of Done remains open.

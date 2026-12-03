# Desktop Workbench refinement

[Roadmap](../../ROADMAP.md)

## Acceptance criteria

| Stage | Scope | Required acceptance |
| --- | --- | --- |
| 10.2 | Workbench UX and editor optimization | Editor group lifecycle, toolbar, merge/maximize, MRU, tab navigation and native regression checks |
| 10.3.1 | Design system and UI responsiveness | Shared light/dark tokens, compact Workbench dimensions, immediate controls, 200 ms tooltips and focused X11 visual check |
| 10.3.2 | Header, Activity Bar and layout management | Responsive Header overflow, durable activity selection, shared layout actions and temporary Focus Mode |
| 10.3.3 | Bottom Panel, Output, Tasks and Status Bar | Transient panel maximization, durable tab selection, scroll-aware Output, task filters and cancellation, and compact Status Bar controls |
| 10.3.4 | Settings, Extensions and Notification Center | Remembered Settings categories, guarded local extension management, and inbox filters with Do Not Disturb |
| 10.3.5 | Command Center and keyboard navigation | Fuzzy search, ranked commands, bounded recents, shortcut reference and visible-region navigation |

## Stage 10.2 implementation — verification pending

The Workbench now has explicit split/close controls, group merge, transient maximization, automatic collapse of emptied groups, and MRU navigation. Tab scrolling, middle-click close, the open-tab menu, content-area drops and split reset improve interaction. Workspace restoration drops empty secondary groups. Search avoids duplicate editor choices; editor session creation occurs when the renderer is rendered instead of when its loader resolves.

Regression tests cover group close/move/merge, persistence, MRU, maximization and closing an empty split through the action registry. These tests have been added but not executed in the connector-only editing environment. Run `task check`, `task test`, `task build` and a focused native X11 smoke with Hello World before marking the stage completed. Verify the PaneForge split sizing, focus, maximize/restore, and drag/drop behavior in particular. Extension UI API v1 remains transient on tab switching; no iframe cache, new dependency or SDK change has been introduced.


## Stage 10.3.1 verification

The Workbench uses shared Carbon-inspired light and dark tokens, compact desktop dimensions, immediate menu and dialog feedback, and visible keyboard focus. Workbench tooltips use a 200 ms delay. Native title hints use webview timing. Indeterminate progress respects reduced motion. [Workbench UI standards](../../WORKBENCH.md#ui-standards)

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
| Focused native X11 check | Verified panel height restoration, divider reset, Ctrl+J, Focus Mode without geometry writes, toolbar switching, retained task filters, and Output pause and resume. A temporary extension fixture verified overflow navigation, frame retention across panel closure, fallback on deactivation, preference restoration on reactivation and cleanup on uninstall. |

Comprehensive native testing, performance measurements, and further polling and virtualization work are deferred to Stage 10.3.6.


## Stage 10.3.4 verification

Settings retains the last category and applies committed preferences through the Go projection. The Extensions dialog supports native directory selection, a manual path, and serialized owner operations. The Notification Center filters the inbox and shares the notification-toasts preference with Settings. API v1 and Core 0.0.1 remain in use. [Workbench behavior](../../WORKBENCH.md#system-modules)

| Check | Result |
| --- | --- |
| `task check` | The initial run caught a Svelte name collision. After correction, `task frontend:check` reported zero errors and warnings, and `task go:vet` passed. |
| `task test` | All 62 frontend tests and all Go packages passed. The added coverage exercises category persistence and highlighting, owner operation guards, stale refresh results, notification filters, and toast suppression and deduplication. |
| `task build` | Built the Linux amd64 executable and rebuilt it after correcting stale command availability when a dialog closed. |
| Focused Chromium check | With simulated Wails responses, verified highlighted search, category restoration, immediate theme changes, the shared Do Not Disturb setting, toast dismissal, continued inbox delivery, severity filtering, and the directory chooser request and returned path. |

Comprehensive native testing and performance measurements are deferred to Stage 10.3.6.


## Stage 10.3.5 implementation — verification pending

The existing fuzzy matcher, bounded owner-scoped command history and function-key binding model are integrated into the Workbench. Built-in providers rank matches; extension providers retain their own search semantics and cancellation. The Command Center highlights matches, groups commands and remembers successful listed argument-free invocations from the center. Type `?` in Search or select Keyboard Shortcuts in the Command Palette for a read-only searchable reference. Ctrl+1/2 focuses an existing editor group, restoring a maximized Bottom Panel if necessary. F6/Shift+F6 cycles available host regions, including the focused editor group, without opening hidden panes. Host keyboard shortcuts do not cross the isolated extension iframe boundary.

Focused regression tests cover fuzzy matching, history, function keys, region order, live context revalidation and owner-aware result deduplication. The connector editing environment cannot run the repository's pinned Go/Node/pnpm/Wails toolchain or native smoke tests. Run `task check`, `task test`, `task build` and focused native X11 checks of keyboard navigation, Command Center and repeated Settings opening before marking this stage completed. Comprehensive Wayland and performance verification remain in Stage 10.3.6.

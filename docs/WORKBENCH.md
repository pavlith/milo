# Workbench UI contract

## Source layers

Universal Workbench implementation belongs to `@pavlith/ide`:

- `pkgs/ide/src/runtime/`: host-independent contributions, menu/action/search registries, universal editor sessions, workspace state and lifecycle. No desktop/mobile, frontend, native or plugin imports.
- `pkgs/ide/src/shared/components/`: presentation context, contribution rendering and shared chrome.
- `pkgs/ide/src/desktop/components/`: header, activity/navigation panes, editor area, command center and status bar. Hosts compose shared components through `@pavlith/ide/shell` and use focused presentation subpaths as needed.
- `pkgs/workbench/src/runtime/`: Milo adapter exports of the same IDE implementation. The frozen mobile composition and its public imports retain the same registry/context identities through these adapters.
- `pkgs/workbench/src/mobile/`: frozen mobile implementation, with host composition in `frontend/src/lib/workbench/mobile/`.

The host supplies storage, translations, native window controls, service connections and trusted registration. Plugin permissions and sandboxed frames stay in Milo. IDE does not depend on Workbench, frontend or domain plugins. The `src/lib/` file-oriented host adapts documents, menus and extra editor actions to the same WorkbenchShell, Header, Activity Bar, Bottom Panel, Status Bar, EditorArea/EditorGroup and CommandCenter used by the contribution host. `@pavlith/ide/shell` exports the canonical presentation; `layout/runtime` exports LayoutRuntime and `appearance` exports AppearanceRuntime and shared appearance controls. Its built-in menu tree is presentation metadata; mutable pre-release menu APIs are removed, and integrations use `api.runtime.contributions.menus`. Listed runtime actions also appear in its Command Palette, and contributed menus use the shared AppMenu renderer with owner-checked dispatch. Browser storage is a public provider adapter; hosts without preferences receive isolated memory storage.

## App Shell

Desktop renders seven regions with up to 32 editor groups in nested horizontal/vertical splits. The Primary Sidebar and Command Center open trusted editors. Each editor group owns its tab bar, active renderer and preview. The Status Bar shows the focused editor and its dirty state.

```text
App Shell
├── App Header
├── App Body
│   ├── Left Sidebar
│   └── Horizontal group
│       ├── Primary Sidebar
│       ├── Resizer
│       └── Workspace
│           └── Horizontal group
│               ├── Center column
│               │   └── Vertical group
│               │       ├── Editor Area (recursive editor splits)
│               │       ├── Resizer
│               │       └── Bottom Panel
│               ├── Resizer
│               └── Secondary Sidebar
└── Status Bar

Settings Dialog
├── Settings Sidebar
└── Settings Content
```

| Region | Role | Behavior |
| --- | --- | --- |
| Header | Milo mark, application menu, Command Center, contributed actions, individual pane toggles and window controls | Fixed at 36 CSS pixels. Wails owns window operations and system decorations. |
| Left Sidebar | Contributed activity selection and Settings | Fixed at 44 CSS pixels. Visible and icon-only at every window size. |
| Primary Sidebar | Context navigation from the selected activity | Requires content. Default width is 20% of the body group. Open range 12–36%. |
| Secondary Sidebar | Contextual views | Starts collapsed and requires content. First opening uses 22% of the workspace width. Open range 12–36%. |
| Editor Area | Editor tabs, editors and optional split | Uses 32 CSS pixel tab strips. The split starts at 50/50 and gives each group at least 25%. Editors stay mounted when the Bottom Panel is maximized. |
| Bottom Panel | Output and Tasks beneath the editor and between the sidebars | Starts collapsed. First opening uses 26% of the workspace. Open range 16–60%. |
| Status Bar | Editor status, notifications, task progress and contributed items | Fixed at 24 CSS pixels. The editor title truncates, contributed items scroll horizontally, and task and notification controls stay visible. |

### PaneForge integration

LayoutRuntime owns the logical shell tree; EditorManager owns the editor topology.
The same recursive renderer projects both into PaneForge. PaneForge reports measured
ratios back to the owner rather than maintaining a second persisted geometry model.
Hidden regions remain mounted, inert and zero-sized. Focus/Zen and panel maximization
are transient projections; they do not overwrite saved sizes. The Activity Bar,
Header and Status Bar are fixed chrome supplied through WorkbenchShell snippets.

Milo persists the validated logical shell through LayoutPersistence under
`milo.workbench.layout.v1`; standalone hosts supply LayoutStorage. Writes are
serialized, coalesced and retryable. Reset restores configured geometry and view
placement. Legacy PaneForge autoSave caches are not used or deleted. Both hosts
share IDE, Document, Data, Minimal and Custom presets. Custom keeps the current
layout; the other presets preserve editor sessions and mounted views.

When both sidebars are open, each can use up to half the width left after reserving 360 pixels for the editor and room for the dividers. Widening the window restores the preferred pane widths. Pointer and keyboard resizing start from the displayed width.

**Ctrl+B**, **Ctrl+J** and **Ctrl+Alt+B** toggle the Primary Sidebar, Bottom Panel and Secondary Sidebar. **Focus Mode** hides both sidebars and the Bottom Panel, including their dividers, while retaining saved layout geometry and preferences. Leaving Focus Mode restores visibility and dimensions. Opening a pane explicitly also leaves Focus Mode. **Reset Layout** leaves Focus Mode, restores the configured sizes, and closes the Secondary Sidebar and Bottom Panel. The Primary Sidebar is visible after reset when the selected activity has content. Both commands keep the editor workspace intact.

### Bottom Panel and Status Bar

The Bottom Panel header scrolls horizontally and provides a tab menu when the tabs overflow. It mounts each panel on first use. Tab order can change without moving the mounted bodies. The toolbar target belongs to the mounted body and survives tab switches and metadata updates. Only the selected, visible tab supplies a visible toolbar. The selected ID and owner persist in the WebKit profile. While the preferred contribution is unavailable, the panel uses the first registered tab and restores the preference when the contribution returns. Uninstall through Milo clears that owner's preference.

The header has dedicated Maximize/Restore and Close buttons. Maximizing fills the center workspace vertically and keeps the editor groups mounted. Restoring reapplies the saved panel height. Focus Mode temporarily hides a maximized panel and restores its presentation on exit. Closing the panel or using **Ctrl+J** to hide it exits maximization. Reset Layout clears maximization and reapplies the configured defaults. Double-click the divider to reset just the panel height to 26%. Editor group maximization remains independent.

The 24 px Status Bar truncates long editor titles and gives contributed items horizontal scrolling. The task progress and notification buttons stay visible alongside contributed items.

Mail reports a status item width of zero while synchronization is idle. During a sync, the item reports its preferred width and displays the operation in the status bar. Desktop toasts and the Notification Center share severity colors, localized content and plugin source labels. Reading or clearing a notification also dismisses its current toast.

### Sidebar responsibilities

The Activity Bar follows the fixed icon sidebar from `sidebar-09` and the content and footer structure in `sidebar-16`. The selected activity has a blue marker. Its button is filled while its Primary Sidebar is visible. Clicking the selected activity toggles the sidebar. Clicking another selects it and shows its views when available. An activity linked to a secondary view reflects the view’s current visibility, including after layout restoration, and toggles it independently of the Primary Sidebar. The selected primary activity ID and its owner are stored in the WebKit profile and restored when the contribution returns. Deactivation hides its views and removes the active marker. Uninstall through Milo clears that owner’s selection. The Primary Sidebar closes from the Activity Bar or layout actions. The Secondary Sidebar has a header close action by default. A sole secondary view can supply its own trailing header action. Sidebars hide when they have no available content. Settings opens the application dialog from the Activity Bar footer. Welcome is available through Help and Search. [Official sidebar blocks](https://www.shadcn-svelte.com/blocks/sidebar)

## Shared settings controls

Desktop uses SettingsChoice and SettingsToggle for schema-driven rows. The host owns asynchronous updates, pending state, defaults, errors and reset. Android keeps its existing SettingControl and theme adapter. Both use the localized SearchInput.

Desktop settings use ModalDialog with a fixed header, search, category navigation and section header. The active SettingsContent owns vertical scrolling. Narrow windows use a horizontal navigation strip. Plugin management remains a separate mode reached through its own action.

### Registering a settings page and field

Register metadata with the existing owner and load the page on demand. The following example uses the Graph translation keys and icon.

```ts
add("settingsPage", {
    id: "milo.graph.preferences", category: "core", order: 30,
    title: "knowledge.title", pluginName: "knowledge.title",
    sections: [{
        id: "defaults", title: "graph.defaults",
        fields: [{
            id: "direction", title: "knowledge.graphDirection",
            options: ["knowledge.graphBoth", "knowledge.incoming", "knowledge.outgoing"],
        }],
    }],
}, { icon: Network, load: () => import("./settings.svelte") });
```

Accept `SettingsPageProps` in the page. Put `focus={section} fallback={group}` on SettingsContent and use `fieldID="defaults"` on the group and `fieldID="direction"` on its SettingsChoice. The fallback handles conditional fields. Group and field IDs must be unique within the page. Graph shares its definitions between registration and rendering. For Go-owned choices and booleans, register the schema with Settings under the service owner and supply both locale dictionaries. The dialog derives those rows from the service projection. [Settings service](MODULES.md#settings)

The dialog and Command Center use the same Desktop index. It includes localized schema, appearance, page, section and field metadata. Search results distinguish core pages from plugin pages and route to a category or page with a section ID. Selecting a group focuses its heading. For example, the Appearance index uses `settings.interface` as the stable ID for the localized Interface group and passes it to SettingsGroup as `fieldID`. The dialog highlights matches and reports their count. A plugin declares searchable destinations through `settingsSections` in its manifest. It receives the selected ID through the SDK Surface context inside the existing iframe.

A page with explicit changes reports `setStatus?.(form.dirty(), form.saving)` in an effect. Plugins use `bridge.setDialogStatus(dirty, saving)` and keep their values inside the frame. Search hides the current page. Dirty and saving pages stay mounted across category changes. A hidden page receives `active=false` and should stop device tests. Escape, outside dismissal and the header close button share the same guard. A pending save blocks closure and dirty drafts require discard confirmation. The opener regains focus on close. [Form examples](DESIGN_SYSTEM.md#declarative-forms)

Desktop restores the shell and editor themes, density, font, icon size, radius, spacing and reduced motion from `milo.appearance.v1` before rendering the shell. The `milo.themes.v1` catalog supplies imported palettes. Reset restores visible appearance defaults and keeps the catalog, language and editor behavior. Desktop uses this profile for every shell theme, including the system theme.

The Go Settings service restores language, notification preferences, editor status, diagnostics and audio configuration. The WebView profile holds Graph preferences and the AI provider, account ID and model in `milo.agent.provider.v1`. The assistant refreshes the account and model catalogs before using the selection. Credentials stay in the native authentication flow.

Run `pnpm -C frontend test:settings` for Chromium coverage with simulated services. Build `task drive:package`, `task contact:package` and `task mail:package` first to include the isolated document tests.

## Mobile Workbench

Mobile search uses the shared clearable SearchInput with touch density. Bottom navigation remains horizontally scrollable and brings the active destination into view. The shell uses the unzoomed visual viewport when available and the layout viewport as fallback, and releases resize listeners with the runtime lifetime. In a compact or obscured viewport, focused text fields can hide the navigation rail to preserve editing space. Native plugin overlays consume Back through their cancel event before route navigation; busy overlays retain ownership of dismissal. Sheets use native system bar or CSS safe-area insets and the visible viewport. Narrow (up to 360 CSS px) and tablet (768 CSS px and wider) rules supplement the shared density tokens.

The UI07 acceptance matrix for UI08 includes 320/360/412 CSS px, tablet and landscape, software keyboard resize and pan, active destination visibility, screen-reader focus, Back while an overlay is open or busy, and safe areas on a native Android device. The implementation and source contracts do not replace device testing.


Android renders Home, Search and Settings with an App Bar and Bottom
Navigation. Nested screens and editor resources use the full screen.
Shared editor navigation opens and focuses resources, and Back closes
them through EditorManager. The mobile shell owns the screen history and
uses the shared search providers in a dedicated Search screen.

Home links to Notifications and Tasks and shows their counts when the Go
snapshots arrive. Settings shows the Android-compatible preference schemas
and opens Output, About Milo and Runtime diagnostics. Action and Search can
open these system destinations. Task results and authorized notification
actions use the same Tasks action. [Mobile system modules](stages/mobile/system-modules.md)

[Mobile design system](stages/mobile/design-system.md) · [Mobile navigation](stages/mobile/mobile-workbench.md)

## Surface lifetime

Primary and secondary panes and bottom panel tabs share a visibility context and one cache per Workbench. A contribution keeps its identity across title, icon, action and order changes. Replacing its component or loader updates the content. Removing the registration releases the instance even if the same owner registers the ID again in the same render cycle.

Use `usePaneVisibility()` to pause presentation work while hidden. Panel providers also receive `visible` and an optional `toolbar` target. Business operations continue independently of presentation.

Retention defaults to persistent. Only a restorable component may opt into `retention: "recreatable"` with both `canEvict` and `prepareEviction(signal)`. The cache targets six inactive recreatable components and a ten-minute idle limit. A veto, exception or two-second preparation timeout keeps the instance mounted. Reactivation or removal cancels pending preparation. The final guard must still approve disposal. Terminal sessions, drafts and active tasks require persistent retention unless they can be fully restored.

## View containers

Trusted host code contributes a `ViewDescriptor` through `ContributionRegistry`. The registry handles owner-scoped IDs, registration rollback and deactivation. Its `views` subscription is the read-only `ViewRegistry`. A `navigation` descriptor holds an action reference and an activity ID. Its active state can follow the focused editor tab. Drive uses this descriptor for its root and trash rows. A `custom` descriptor selects a primary, secondary or overlay location and supplies an eager Svelte component or a lazy loader. The registration takes serializable metadata and runtime providers separately. Sidebar availability can depend on the existing action context through `when`. Navigation dispatch rechecks the action using the contribution owner.

The active activity forms the primary container. Available secondary contributions form the secondary container. Both use `SidebarPart`, and each component contribution renders in a `ViewPane`. A container with multiple panes has disclosure buttons and keeps each refresh action beside its pane. A single pane uses the container header, with the activity title in Primary and the view title in Secondary. A pane mounts on its first visible expansion. Collapsing a pane, switching activities or hiding a contextual inspector keeps the registered component mounted by default. The pane’s layout menu moves a pane up or down among its siblings. A primary contribution that opts in with `movable` can move into Secondary or return to its original activity. If an activity’s views have all moved, the Activity Bar opens Secondary. The Workbench moves keyboard focus to the relocated pane’s layout menu. Preferences use view IDs, and the Workbench resolves them against available contributions on each projection. Temporarily deactivated contributions recover their placement when they return. Reset Layout clears collapse, ordering and placement preferences, while LayoutRuntime retains pane sizes in its versioned snapshot.

Container and view actions reference the shared ActionRegistry. A container can put actions in its header, the Create menu or the overflow menu. Navigation views can also declare inline actions. The renderer uses action availability and ownership at dispatch, with metadata for order, label, icon, visibility and destructive intent. An activity contributes to the container header, and the sole view's header actions join it when there is one pane.

Header controls reserve their width. Refresh is revealed on header hover or keyboard focus within the header and stays visible while its handler is running. It ignores repeat activation until the handler settles. The plus button runs a sole Create action directly or opens a menu in declared order. The menu restores focus to the trigger when dismissed.

An Activity Bar entry linked to a secondary view opens that view on its own in the Secondary Sidebar. The AI Assistant keeps its own header when another view becomes available. The header's overflow menu can switch to those views. The Workbench remembers the last secondary view selection and keeps mounted views alive when they are hidden.

External UI runs in the isolated plugin iframe. The host adapts its validated manifest entry into a custom view and chooses the container. Typed data renderers such as list, table, tree and board are available inside that surface. [Plugin UI](PLUGINS.md#standard-collection-ui)

## Unified Header

Milo uses Wails 3 frameless mode on Linux. Empty Header space uses Wails drag regions, and the menu, Command Center and buttons opt out of dragging. A double-click on empty Header space toggles maximize/restore. The window buttons call the Wails runtime for minimize, maximize/restore and close. The maximize button reads the initial native state and follows Wails window events, including changes from the window manager. Wails handles edge resize and the host sets a minimum window size of 720 × 480. Launch with `task run:native` to use system decorations on Linux. Use `task run:x11` or `task run:wayland` to select a graphics backend for the current launch. Other platforms use system decorations by default. The Workbench Header stays available with system decorations and in browser previews. [Wails frameless windows](https://v3.wails.io/features/windows/frameless/)

The centered Command Center has separate Search and Commands buttons with their registered shortcuts in tooltips. Both modes share one dialog positioned under the header. File contains only Quit; View controls the three panes, offers Focus Mode and Reset Layout, and exposes editor operations including split, navigation, focus and close. It also opens Output and the Notification Center. Edit and Help menu roots remain registered for contribution compatibility but are hidden. Welcome remains available from Search. Menubar supports keyboard navigation and View exposes each pane's open state as a checkmark.

Three individually accessible icon buttons toggle the Primary Sidebar, Bottom Panel and Secondary Sidebar, reflecting open state and action availability. Each pressed icon fills the part of its outline that represents the open pane. Focus Mode and Reset Layout remain in View and the Command Palette. At widths below 960 CSS pixels all contributed Header Actions appear in the overflow menu. At wider widths up to two icon actions appear inline, with the remaining actions in overflow. The Command Center and window controls use the shared tooltip provider.

Use the source selector in Search to choose all providers or one registered scope. Providers keep their own cancellation, timeout, result limit and action routing. An isolated plugin can invalidate its provider's results when it acknowledges a data change. A declarative editor action can reveal its own activity when routing to a collection, such as a saved group.

### Plugin modal editors

Declare a dialog contribution and bind it to an action. Workbench creates an owner-scoped dialog in a shadcn-svelte portal and mounts the plugin document in its sandbox inside that dialog. The outer Dialog supplies the title, focus trap and dismissal controls. The plugin supplies the fields, scrollable content and footer. Escape and Cancel use the same close request. A pending save blocks dismissal, and a dirty form prompts for discard. Window close and plugin deactivation use the same protection. Successful completion unmounts the surface and restores focus to the invoker. [SDK dialog contract](PLUGINS.md#opening-modal-editors)

A resource dialog can declare `reuseEditor` with an owned resource editor ID.
If that editor already holds the resource, Workbench focuses it and delivers
the requested anchor to it. Otherwise Workbench opens the dialog and delivers
the anchor to that dialog instance.

## Menu Registry

The trusted Workbench builds the application menu from a local typed registry. A section is a top-level menu. Items, groups, separators and submenus use a parent ID to join an existing section, group or submenu. Siblings sort by order with registration order breaking ties. Contributions support visibility and enabled predicates. An item references an action ID and may supply a presentation label and checked predicate. The Menubar reads shortcut labels from Action metadata.

Each registration has an owner and a globally unique menu ID under that owner's namespace. Registering returns a disposer. The registry also supports unregistering by ID and removing all entries owned by one owner. Removing a parent makes its descendants unreachable. Surviving registrations from other owners can reappear when a compatible parent returns. Selection rechecks that the item and its ancestors are still available and resolves the action using its ID and the item's owner.

The component sends selections to the Action dispatcher. The Contribution Registry registers menu metadata and binds disposal to its owner. The future plugin host will derive owner identity from the session, validate attachment targets and authorize action invocation against that identity and the session's capabilities. [Module contracts](MODULES.md#action) · [Plugin contributions](PLUGINS.md#menu-contributions)

## UI standards

Desktop starts at compact density and Android starts at touch density. AppearanceRuntime resolves shell/editor themes and instance-scoped semantic/appearance variables for Desktop and standalone hosts, including their portaled UI. The native platform receives the resolved light/dark scheme for system integration. Frozen Android retains its existing theme adapter. Keep the existing Workbench geometry for header, activity bar, editor tabs and status bar. Native title hints, such as full labels on truncated tabs, follow the webview's timing. [Design system](DESIGN_SYSTEM.md)

## Tab and editor model

An editor type declares its namespaced ID, owner, title, optional Lucide icon, lazy Svelte loader and singleton or resource behavior. A resource is a stable opaque string interpreted by its editor type. Resource registrations describe the reference and can opt in to restoring supported references. Singleton registrations can opt in to restoration. Registrations can disable preview.

An editor tab has its own instance ID, owner ID, editor type ID, optional resource reference, title and icon metadata, group ID, and pinned, preview and dirty flags. Each editor group keeps an ordered list of instances and its own active tab. The Workbench also tracks the focused group. The manager deduplicates resource opens by type and reference within the target group. **Open New Instance** opens an independent instance of a resource. Singleton editors focus their existing instance across groups.

The registry rejects duplicate IDs and validates owner namespaces. Registration returns a disposer and the registry supports removing all registrations for an owner. Renderer loads are shared by a live registration. The group mounts only its active renderer and shows loading, unavailable and retry states as appropriate. Editor sessions are keyed by tab instance and remain available across renderer unmounts, focus changes and group moves.

### Tab operations and previews

The View menu and Command Palette expose group actions. The split button remains on the tab rail.

An editor contribution can request preview when opening an editor. Opening an editor through the Command Center creates a permanent tab. Each group has at most one preview. Opening another preview replaces that eligible tab in place. The preview label is italicized. Double-click, **Keep Open**, editing, pinning or opening the resource permanently promotes it. Dirty and pinned tabs stay open when a new preview replaces an eligible clean preview.

Close tabs with their close control or the middle mouse button. Inactive clean tabs reveal the close control on hover or keyboard focus without changing their width. Scroll an overflowing tab bar horizontally with the mouse wheel. Search also lists open tabs. Closing an active tab prefers the previous remaining tab and then the next at the start. Close Others, Close to the Right and Close All protect pinned tabs. Explicitly closing a pinned tab is supported. Pinned tabs stay at the front when reordered. Reopen keeps up to 20 recently closed entries in memory, skips unavailable editors and restores the tab in the focused group. Automatic preview replacements do not enter the history.

### Dirty state and close

An editor type can create a per-instance session with a state change callback and optional `save`, `discard` and `dispose` operations. Renderers receive the session and the manager-backed save and discard operations. The session reports dirty state on edits. A provider returning `true` completes save or discard. A failed operation, cancellation or a new edit that arrives during an asynchronous operation keeps the editor open. Disposal releases the session after closing or replacing a clean preview.

One shadcn-svelte Alert Dialog handles individual, bulk, group, owner and application close decisions. Cancel leaves the requested tabs open. For bulk closes the manager collects decisions before performing them, then runs saves before discards and removes tabs once operations succeed. Group close preserves pinned tabs by moving them with their sessions to the remaining group. Quit checks all groups, including inactive and pinned tabs. The Go host uses Wails `RegisterHook` on `WindowClosing` and `ShouldQuit` to relay the request to the same manager. [Wails window events](https://v3.wails.io/features/windows/events/)

### Groups and keyboard

The group toolbar uses the shared non-wrapping Toolbar and ShellAction controls. An empty editor uses the shared EmptyState. Each group toolbar has **Split Editor Right** and **Split Editor Down** controls and a **Close Editor Group** button when multiple groups exist. Splitting nests a new stable group beside the focused group. Splitting opens the current resource in the new group as a separate instance when possible; a singleton remains unique and may instead be moved there. An explicitly created empty split remains available until populated or closed. A group that becomes empty after closing or moving its last tab is removed automatically, with focus transferred to a surviving group. At least one editor group always remains.

Drag tabs along or between tab bars, or onto the content area of another group where the host receives drag events. Moving preserves identity, pins and sessions. A moved preview becomes permanent if the destination already has a preview. Each split resizer supports pointer and keyboard input; double-click resets that split to equal shares. Nested split IDs and measured ratios belong to the editor workspace snapshot.

**Merge Editor Groups** moves all tabs and sessions into the selected group without closing them. **Maximize Editor Group** temporarily hides the other groups and dividers without unmounting their content or modifying the saved split proportions. **Restore Editor Groups** restores the split. Focusing the other group also restores it. Closing or merging a group clears maximization.

| Shortcut | Operation |
| --- | --- |
| Ctrl+Tab / Ctrl+Shift+Tab | Cycle recently used tabs in the focused group, in either direction |
| Ctrl+W | Close the active tab, or close the focused empty split group |
| Ctrl+Shift+T | Reopen the most recently closed tab |
| Ctrl+Backslash | Split Editor Right |
| Ctrl+Shift+P | Open Command Palette |
| Ctrl+P | Open Search |
| Left / Right on a focused tab | Activate the adjacent tab in visual order, wrapping at either end |
| Home / End on a focused tab | Activate the first / last tab in the group |
| Shift+F10 on a tab | Open its context menu |

One Workbench listener checks registry bindings against the active editor, group, group count, focused editable control and active dialog layer. A matching context-specific binding takes precedence over a global one. Within that rank a logical key match takes precedence over a physical fallback. Equally ranked conflicts leave the event untouched. Disabled actions do not claim a shortcut. Repeats, IME composition and events already handled by the focused control are ignored. Editable controls accept only bindings explicitly enabled there. The palette, Search and modal dialogs isolate Workbench shortcuts. Browsers may reserve tab and window shortcuts. **Focus Other Editor Group**, **Move to Other Editor Group**, **Close Editor Group**, **Merge Editor Groups** and **Maximize Editor Group / Restore Editor Groups** are also available in the menus and palette. The MRU cycle remains stable while the modifier is held and resets on modifier release, pointer interaction or window blur. Unmodified tab navigation follows the group's visual order rather than MRU order. Focus recovery resolves the active tab within the currently focused group, falling back to that group's open-editor control when the tab no longer exists.

### Command Palette and Search

Palette mode starts with `>` and filters available commands immediately. Typing `>` as the first character enters palette mode, and removing it returns to Search. Search groups results by provider. Local editor results list open tabs first and omit a registered choice that is already represented by an open tab. Ctrl+P with an empty query provides quick access to open editors. Settings results open the matching category, page or field in the Settings dialog. Task history results open the Tasks panel. Pending providers leave completed groups usable. Failed or timed-out groups show their own status using shared UI feedback; loading and empty results use the same feedback components as the rest of the Workbench. Use arrows and Enter to select, and Escape to close and restore focus to the previous control.

### Workspace storage

The `milo.workbench` key stores version 3 and an `editor` object with `focusedGroupId`, ordered `groups`, and optional version-1 `layout` topology. Topology validates exact group membership, bounded depth and unique IDs before restoration. Existing flat editor snapshots have an implicit horizontal topology; no profile keys are deleted. Removed/unavailable groups are pruned from the restored tree, and surviving branch sizes and IDs are retained. Each group stores its ID, active tab ID and ordered tabs. Persisted tab fields are `id`, `ownerId`, `editorTypeId`, optional `resource`, `pinned` and `preview`. The current registry supplies labels and icons when restoring tabs. Validation drops duplicate IDs, missing editor registrations and unavailable resources. Empty secondary groups are not restored; if all groups are empty, one remains. Malformed or unsupported snapshots fall back to the default workspace. Shell geometry and visibility persist independently under `milo.workbench.layout.v1`; editor split ratios persist with their topology. Editor workspace writes are debounced and identical snapshots are skipped; approved window shutdown flushes the latest state before closing.

The workspace snapshot contains metadata. Dirty state, drafts, renderer state, MRU history, maximization and close history stay in the current session. Desktop preferences use the Settings service and the WebView profile described above. API v1 plugin editors have transient state and open in a session after activation. Switching to another tab can still recreate a plugin iframe and lose local component state; group maximization alone keeps mounted renderers. No persistent iframe cache or SDK change is introduced.

## System modules

Milo renders the Workbench in English or Russian. **Settings → General → Language** uses shared Settings storage on desktop and Android. The default **System** follows the device locale and falls back to English for other languages. Changing or resetting the preference applies immediately and keeps open editors and plugin sessions. The active locale also controls UI date, time and number formatting. [Plugin localization](PLUGINS.md#localizing-a-plugin)

### Desktop presentation

- **Settings** opens as a modal from the Activity Bar, Command Center or **Ctrl+,**. Closing it returns focus to the control that opened it when that control is still available. Category navigation switches to a horizontal strip at narrow widths. The last non-Plugins category is saved in the WebKit profile, with a fallback while its settings are unavailable. Search spans all registered categories and shows highlighted matches and a result count. Rows show defaults and overrides. Reset an individual row directly or confirm a category reset. Changes apply through the Go projection as soon as they commit.
- **Output** filters retained logs by minimum visible severity, owner and text, including structured fields. Select rows to copy specific records or copy all matching rows. Scrolling away from the bottom pauses following new records. Returning to the bottom or using **Scroll to Bottom** resumes it.
- **Tasks** shows running progress, elapsed time and recent outcomes with failure details. Filter by status in the Tasks toolbar. The **Cancel** control sends one request per run and shows **Cancelling** while Go acknowledges and finishes the task. The Status Bar shows the average progress across active tasks, with an indeterminate indicator if any progress is unknown. Open Tasks from the Bottom Panel, Command Center, the Status Bar indicator or a task notification.
- **Notifications** opens from the Status Bar bell or View. Filter the inbox by All, Unread and severity. The pinned bell keeps the total unread count and shows 99+ at 100. Do Not Disturb turns off the same **Notification toasts** preference available in Settings and dismisses shown notification toasts. New items still reach the inbox. Mark one or all as read, dismiss an item or clear the in-app history. Toast and inbox actions continue to resolve and dispatch with the notification owner.
- **Plugins** opens directly from its puzzle icon above Settings in the Activity Bar or the Command Center, using the shared settings modal. Choose a trusted local package folder in the native dialog or enter its absolute path. Search and filter installed packages, review their API version, permissions and diagnostics, then activate explicitly. The row menu confirms uninstall and explains that plugin data is retained. [Plugin management](PLUGINS.md)

Output and Tasks suspend hidden list rendering while retaining view state. Output also releases its log projection subscription while hidden and reloads the Go snapshot on reopening. Elapsed time updates only while the running list is visible. Go continues to retain records and tasks, and the Tasks projection continues to reconcile snapshots. [Module APIs](MODULES.md#implemented-services)

## Contribution Registry

Trusted hosts register contributions through the `ContributionRegistry` exported by `@pavlith/ide/runtime`. Use `register(owner, kind, metadata, runtime)` for a single registration or `activate(owner, add => …)` for a synchronous batch. Both return an asynchronous disposer. A failed batch rolls back its registrations in reverse order. IDs use the owner's namespace and must be unique within their kind. Regions and attachment targets, titles, order, and action references are declarative metadata. Lucide components, Svelte components and loaders, predicates, editor session factories, action handlers, and provider queries are supplied as trusted runtime values.

| Kind | Workbench use |
| --- | --- |
| Activity | Activity Bar icon with an optional action reference. Activities with navigation open the Primary Sidebar. |
| View | Action-backed navigation or components attached to an activity, and components in the Secondary Sidebar or overlay. |
| Editor | Lazy editor type with session and restore behavior. Singleton types provide a default Open Tab choice. Resource types can declare choices for Open Tab and Search. |
| Menu | Sections, groups, submenus, items and separators in the application Menubar. |
| Header action | Desktop Header button or Android action sheet item scoped by `mobileDestination`. |
| Mobile destination | Trusted Android screen with primary or nested placement and a component or lazy loader. |
| Panel | A tab in the bottom Panel with an optional toolbar target. |
| Status item | Component aligned at the start or end of the Status Bar. |
| Action | An executable command with contextual availability, arguments and optional shortcut. |
| Search provider | A bounded, cancellable query source for Search. |

Both hosts render activities, views, panels and status items from live contribution catalogs. The standalone file-host APIs adapt these catalogs and route view changes through `update(owner, kind, metadata, runtime)`, which updates a live registration while preserving its disposer. Menus, editors, actions and search use their runtime registries. Go-owned actions and providers reach Milo through the existing catalog projection. Equal orders preserve registration order, with Search providers using ID order to keep result groups stable. An empty catalog leaves the editor area available.

`removeOwner(owner)` releases all contributions registered under that exact owner. Disposing a registration batch releases only its own entries. Before either operation removes editor types, the Editor Manager closes affected tabs through its existing dirty-state flow, including pinned tabs. Cancellation or an unsuccessful save leaves the contributions active. The test-only fixture registers each kind and exercises cleanup without shell changes. The local plugin host binds the owner to the activation and uses sandboxed frames for external UI. [Plugin contracts](PLUGINS.md)


### Command Center and keyboard navigation

Use **Ctrl+P** for Search, **Ctrl+Shift+P** for commands, and **Ctrl+,** for Settings. Built-in search ranks fuzzy matches, highlights matching title and description text, and prioritizes open editors. The empty Command Palette places recent successful commands first, with a bounded owner-scoped history of listed argument-free invocations from the center. Search providers retain their cancellation, timeouts and ownership checks. Type **?** in Search or run **Keyboard Shortcuts** to filter a read-only list of registered bindings.

**Ctrl+1 / Ctrl+2** focuses an existing editor group; a maximized Bottom Panel is restored when necessary. **F6 / Shift+F6** cycles the visible, available host regions. Hidden or collapsed panes are skipped. These commands do not change saved layout geometry. The isolated plugin iframe remains a separate focus boundary. Native text editing, IME handling and modal isolation remain in effect.


## Knowledge and AI source navigation

Knowledge screens use the shared resource links, metadata previews and relation views. AI uses the exact local delivery receipt to display historical text, revision, fragment address, heading, ordinal and partial state. A fragment citation focuses the matching receipt. Opening a document block requires a verified same-revision block and containment relation in that receipt. The open action resolves the current resource through the owner. Receipt previews use delivered metadata and text directly. [AI context](stages/desktop/agent.md)

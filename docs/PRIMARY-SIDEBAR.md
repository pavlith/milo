# Primary Sidebar contract

Desktop plugins use a Workbench-owned header and shared navigation primitives.

- Contribute global creation actions via manifest `sidebarActions` with `placement: "create"`. Workbench chooses a direct plus button or a plus menu. Refresh and view-layout controls are host-owned. Keep account connection and configuration in Settings.
- Use `PrimarySidebar`, `SidebarMenu` and `NavigationItem` for destinations; `SidebarSection` for disclosure-only groups; `SidebarTreeItem` and `TreeView` for expandable selectable resources. The caret expands, the label activates. Use `SidebarFeedback` or `PageStatus` for loading, empty, retry and pagination.
- Row actions use `SidebarControl`: prefer overflow on hover/focus and the same context menu; keep active cancel actions visible. Retain confirmation for destructive operations. F2/Delete apply only to supported rows.
- Vertical arrows/Home/End move focus across visible destinations. Enter/Space activate. Left/Right disclose and move between parents and children. Drive retains drag-and-drop and operation semantics.
- Save bounded presentation state with `readSidebarState` / `sidebarStateJSON` (`selected`, `expanded`, `scrollTop`). Active Workbench resources take priority. Use stable IDs, not translated labels; migrate older saved state without storing resource data.
- Keep provider queries, mutations, permissions, localization and resource resolution in each plugin. Mount expensive child queries only when needed. Preserve mobile presentation.

References: Contacts (flat destinations + groups), Tasks (flat statuses), Mail (accounts, unread counts, drafts), Drive (storage roots, recursive file tree).

## Visual contract

- Row height and action hit areas follow the active density; label spacing, row padding, groups and branch indentation use `--milo-sidebar-*` tokens. Section disclosure and tree disclosure share the same leading columns when an icon is present. Disclosure alone never paints a selected background.
- At content widths up to 224 px, compact the horizontal gaps and indentation, not the control hit area. Cap recursive indentation to preserve a readable row, and keep overflow actions in a reserved slot so labels do not jump on hover. Long titles, badges and counts truncate independently; their full accessible text remains available.
- The sidebar playground has 160/200/240/320 px width presets, existing theme and density switches, long titles, counts, overflow actions and nested tree rows. Check both themes and compact/comfortable/touch density before changing the contract.

# Primary Sidebar contract

Desktop plugins use a Workbench-owned header and shared navigation primitives.

- Contribute global creation actions via manifest `sidebarActions` with `placement: "create"`. Workbench chooses a direct plus button or a plus menu. Refresh and view-layout controls are host-owned. Keep account connection and configuration in Settings.
- Use `PrimarySidebar`, `SidebarMenu` and `NavigationItem` for destinations; `SidebarSection` for disclosure-only groups; `SidebarTreeItem` and `TreeView` for expandable selectable resources. The caret expands, the label activates. Use `SidebarFeedback` or `PageStatus` for loading, empty, retry and pagination.
- Row actions use `SidebarControl`: prefer overflow on hover/focus and the same context menu; keep active cancel actions visible. Retain confirmation for destructive operations. F2/Delete apply only to supported rows.
- Vertical arrows/Home/End move focus across visible destinations. Enter/Space activate. Left/Right disclose and move between parents and children. Drive retains drag-and-drop and operation semantics.
- Save bounded presentation state with `readSidebarState` / `sidebarStateJSON` (`selected`, `expanded`, `scrollTop`). Active Workbench resources take priority. Use stable IDs, not translated labels; migrate older saved state without storing resource data.
- Keep provider queries, mutations, permissions, localization and resource resolution in each plugin. Mount expensive child queries only when needed. Preserve mobile presentation.

References: Contacts (flat destinations + groups), Tasks (flat statuses), Mail (accounts, unread counts, drafts), Drive (storage roots, recursive file tree).

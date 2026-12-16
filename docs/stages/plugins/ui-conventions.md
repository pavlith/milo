# Plugin UI conventions

Contacts, Drive, Mail and Tasks compose the same UI and view packages. Domain-specific behavior belongs to the plugin, not the host or a shared component.

## Surface ownership

- Primary Sidebar: navigation and actions on navigation items. Account connection, credentials and persistent preferences belong in Settings.
- Editor: current collection or entity, immediate actions, filtering, sorting, selection and context menus.
- Secondary Sidebar: entity details using EntityDetails, ContentHeader, PropertySection and PropertyList.
- Panel: asynchronous operations, progress and errors.
- Settings: persisted provider and display preferences.

## Shared composition

Use DirectoryToolbar, FilterPopover and FilterChips for collection controls; SelectionToolbar and SelectionCheckbox for bounded selection. Keep keys stable across pagination, and use CollectionView for loading, empty, retry and pagination states. Use DataTable, ListView/ListItem, GridView/GridTile or Board as appropriate to the content. Use EntityActionMenu for object actions, and do not nest interactive buttons. Use TreeView and TreeToggle for separately selectable, expandable tree nodes; preserve keyboard focus.

## Appearance

Use the existing Milo spacing, row, control, motion, focus, radius and semantic color tokens. Interactive ListItem rows share hover, focus and selected states; DataTable owns its header and row states; SelectionToolbar owns its surface. Plugin CSS may handle domain layout (e.g. Mail preview lines, contact avatars, Drive thumbnails) and responsive behavior, not duplicate shared visual states. Different content can require different row heights; do not force a one-line row onto multiline mail or a board card. Use the existing density context, rather than inventing another independent density system.

## Verification

Run the repository frontend checks and plugin builds; verify desktop and mobile layouts, keyboard navigation, empty collections, long labels and selection limits. Verify isolated plugin surfaces in the native host, especially drag and drop. Source-level regression tests are not a substitute for native interaction testing.

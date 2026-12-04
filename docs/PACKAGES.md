# Shared frontend packages

Milo uses a single pnpm workspace. Packages are internal MIT-licensed implementation; the public extension bridge and compatibility entrypoints remain in sdk/typescript. Huly is an architectural reference, not a source dependency.

## Current migration (P02 package boundaries)

- `@milo-platform/theme`: canonical host color tokens and Tailwind theme mappings; preserve the existing palette and host layout rules.
- `@milo-platform/ui`: portable Button, Avatar, SearchInput and Segmented plus shared CSS and settings styles. SDK entrypoints delegate to these implementations without changing their public props.
- All seventeen shadcn groups live in `pkgs/ui/shadcn/`; the host imports package exports directly; TypeScript compatibility entrypoints remain for existing tests. Shared class utilities and Tailwind menu/focus utilities also live in the package. Dialog, Command and Sonner receive reactive labels through the shared UI context; host translation dictionaries remain in frontend. The extension fallback palette remains unchanged; host appearance still flows via the SDK bridge.

- `@milo-platform/workbench`: host-independent contribution and menu registries, editor models and lifecycle, actions, search, shared runtime and navigation. Frontend imports the package exports directly; legacy TypeScript entrypoints remain as compatibility re-exports. Desktop layout, Activity Bar, Header, Editor Area, contribution rendering, workspace persistence and layout actions also live in the package. Host shells inject translations and preference storage; native window controls are explicit props. Command Center, Application Menu, Panel, Status Bar, mobile UI primitives, mobile navigation and search also live in the package. Host composition roots, service-specific mobile screens, native adapters, dictionaries and host contribution registration remain in frontend. The Status Bar receives the editor-status preference via a host wrapper.

- `@milo-platform/view`: dependency-free TypeScript cursor pagination, stale-request guards, bounded selection and localized list-date formatting, plus Svelte ListView, ListItem and EmptyState. The list preserves keyed identity and native HTML semantics; callers supply styling, row content and actions. Mobile Notifications uses the same keyed list. Shared sorting, term filtering and grouping drive settings on both hosts. TreeView renders keyed disclosure branches and mounts children only when expanded; Mail retains folder fetching, actions and expansion ownership. It is not a full ARIA tree keyboard widget. DataTable supplies keyed rows, native headers and caller-provided cells (Logger). ObjectPresenter resolves trusted components from a caller-owned typed catalog (Tasks on both hosts); it is not a new global registration system. Object editing delegates to the existing owner-scoped Workbench EditorRegistry and EditorManager via openObjectEditor, retaining host authorization before opening. Mail and Contacts consume these exports in their shared Linux/Android UI. The root workspace declares the package for sources outside individual frontend directories, and frontend consumers declare it explicitly. Keep domain filtering on the Mail backend and preserve existing UI behavior.

## Target packages

| Package | Responsibility |
| --- | --- |
| theme | Tokens, theme variants, typography |
| ui | shadcn primitives and shared UI |
| workbench | Shell, navigation, editor tabs, widgets, commands, desktop/mobile composition |
| view | Cursor pagination and reactive page state, selection, dates, lists, collection helpers, disclosure trees, DataTable and typed object presentation |
| editor | Rich text, markdown, highlighting |
| media | Attachments, previews, upload |
| calendar | Date and event presentation |
| kanban | Board layout and interaction |
| gantt | Timeline and scheduling |

Create packages only when consumers exist. Do not copy Huly EPL-2.0 code into MIT packages. Avoid imports from packages into frontend or domain plugins; pass runtime capabilities explicitly. Native bindings and plugin isolation stay at the existing host boundary.

The reactive page controller receives a caller-owned loader and item key. Mail uses it for accounts, folders, messages and drafts across Linux and Android. The draft view uses the shared keyed list and retains the loaded page count when a Mail revision refreshes the open list.

The frontend test suite checks imports across every shared package, including direct paths and native runtime imports. A04 continues with the application, navigator and widget models. A06 and A07 cover shared presentation and its Mail consumers. Adapt each contract with its first consumer and use the existing contribution registry for ownership. Host composition roots own platform and service lifecycle. The Taskfile and CI cover Linux, Android, standalone Mail and Hello World.

Contacts adds ViewSelector, ViewOptions, FilterBar, FilterButton, ObjectSearchBox, ValueSelector, MasterDetail, GroupedList and attribute presentation to `pkgs/view`. Existing selection, navigation and ObjectPresenter retain their entrypoints. Person, organization, groups, channels, avatar editing and duplicate comparison live in `plugins/contact/shared`. The SDK exposes the bounded Contacts recipient service from the host to Mail. [Reference and audit](stages/extensions/contact.md)

# Shared frontend packages

Milo uses a single pnpm workspace. Packages are internal MIT-licensed implementation; the public extension bridge and compatibility entrypoints remain in sdk/typescript. Huly is an architectural reference, not a source dependency.

## Package boundaries

The UI component inventory, token ownership and upcoming consolidation work are maintained in the [design system](DESIGN_SYSTEM.md).

- `@milo-platform/theme`: canonical Carbon-inspired semantic colors and Tailwind mappings. The Workbench imports `styles.css` and isolated extensions use `extension.css` for the same tokens and a transparent document surface.
- `@milo-platform/ui`: portable Button, Avatar, SearchInput and Segmented plus shared workspace and settings styles. SDK entrypoints delegate to these implementations without changing their public props.
- All seventeen shadcn groups live in `pkgs/ui/shadcn/`; the host and tests import package exports directly. Shared class utilities and Tailwind menu/focus utilities also live in the package. Dialog, Command and Sonner receive reactive labels through the shared UI context; host translation dictionaries remain in frontend. Isolated plugins start from the same semantic theme and receive host appearance through the SDK bridge.

- `@milo-platform/workbench`: host-independent contribution and menu registries, editor models and lifecycle, actions, search, shared runtime and navigation. Frontend imports the package exports directly. Desktop layout, Activity Bar, Header, Editor Area, contribution rendering, workspace persistence and layout actions also live in the package. Host shells inject translations and preference storage; native window controls are explicit props. Command Center, Application Menu, Panel, Status Bar, mobile UI primitives, mobile navigation and search also live in the package. Host composition roots, service-specific mobile screens, native adapters, dictionaries and host contribution registration remain in frontend. The Status Bar receives the editor-status preference via a host wrapper.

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

The reactive page controller passes an abort signal to caller-owned loaders and ignores results from replaced requests. Mail uses it for accounts, folders, messages and drafts across Linux and Android. The draft view retains its loaded page count on revision refresh. Mail, Contacts, Drive and My Tasks use the same loading, failure and empty-state component for their primary lists. My Tasks supplies its status labels, card content and status selector to the reusable board. The status selector works with a keyboard and on touchscreens.

The frontend test suite checks host boundaries, declared dependencies, literal dynamic imports and cycles between workspace packages. It covers shared packages, the TypeScript SDK, first-party plugins, Hello World and the Workbench. Host composition roots own platform and service lifecycle.

Contacts adds ViewSelector, ViewOptions, FilterBar, FilterButton, ObjectSearchBox, ValueSelector, MasterDetail, GroupedList and attribute presentation to `pkgs/view`. Existing selection, navigation and ObjectPresenter retain their entrypoints. Person, organization, groups, channels, avatar editing and duplicate comparison live in `plugins/contact/shared`. The SDK exposes the bounded Contacts recipient service from the host to Mail. [Reference and audit](stages/extensions/contact.md)

## Extension maintenance

Mail, Contacts, Drive and My Tasks use the public `@milo-platform/extension-ui` exports, a shared desktop surface and the host's bundled Android adapter. Each plugin owns a root manifest and dictionaries in `locale/`, a Go backend in `backend/`, shared domain UI and clients in `shared/`, an isolated entrypoint in `frontend/`, and trusted adapters in `mobile/`. Keep extension-specific services behind the public SDK and their explicit host grants. The four plugins and Hello World use the shared Taskfile, Vite settings and packaging scripts in `build/plugins/`. Their packages include the Milo license and notices for bundled frontend and linked Go dependencies.

The Core extraction retains the Slicer MIT attribution in the root license. The shared shadcn components retain their MIT notice in the Linux release. Mail records its Petchkin design reference, and the extension stages link the Huly models used for behavior and UI reference. [Core extraction](stages/desktop/core.md), [Shadcn notice](../build/linux/licenses/shadcn-svelte.txt), [Mail reference](stages/extensions/mail.md), [Drive and My Tasks references](stages/extensions/drive-tasks.md)

The source and history review compared Huly grouping and card presentation, Slicer's command palette, Petchkin's mail folder tree and the shadcn-svelte control APIs with their Milo consumers. Milo's board and lists use typed caller-provided data. The donor references and attribution are recorded with the corresponding stages.

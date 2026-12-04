# Shared frontend packages

Milo uses a single pnpm workspace. Packages are internal MIT-licensed implementation; the public extension bridge and compatibility entrypoints remain in sdk/typescript. Huly is an architectural reference, not a source dependency.

## Current migration (P02 host-independent presentation)

- `@milo-platform/theme`: canonical host color tokens and Tailwind theme mappings; preserve the existing palette and host layout rules.
- `@milo-platform/ui`: portable Button, Avatar, SearchInput and Segmented plus shared CSS and settings styles. SDK entrypoints delegate to these implementations without changing their public props.
- All seventeen shadcn groups live in `pkgs/ui/shadcn/`; the host keeps re-export entrypoints and aliases for existing imports. Shared class utilities and Tailwind menu/focus utilities also live in the package. Dialog, Command and Sonner receive reactive labels through the shared UI context; host translation dictionaries remain in frontend. The extension fallback palette remains unchanged; host appearance still flows via the SDK bridge.

- `@milo-platform/workbench`: host-independent contribution and menu registries, editor models and lifecycle, actions, search, shared runtime and navigation. Existing frontend imports are compatibility re-exports. Desktop layout, Activity Bar, Header, Editor Area, contribution rendering, workspace persistence and layout actions also live in the package. Host shells inject translations and preference storage; native window controls are explicit props. Command Center, Application Menu, Panel, Status Bar, mobile UI primitives, mobile navigation and search also live in the package. Host composition roots, service-specific mobile screens, native adapters, dictionaries and host contribution registration remain in frontend. The Status Bar receives the editor-status preference via a host wrapper.

## Target packages

| Package | Responsibility |
| --- | --- |
| theme | Tokens, theme variants, typography |
| ui | shadcn primitives and shared UI |
| workbench | Shell, navigation, editor tabs, widgets, commands, desktop/mobile composition |
| view | Lists, tables, trees, selection, filtering |
| editor | Rich text, markdown, highlighting |
| media | Attachments, previews, upload |
| kanban | Board layout and interaction |
| gantt | Timeline and scheduling |

Create packages only when consumers exist. Do not copy Huly EPL-2.0 code into MIT packages. Avoid imports from packages into frontend or domain plugins; pass runtime capabilities explicitly. Native bindings and plugin isolation stay at the existing host boundary.

Next: verify P02 presentation, simplify host composition and compatibility imports, then adapt application, navigator and widget models and data views. Build and verify Linux/Android and standalone Mail/Hello World through existing Taskfile/CI.

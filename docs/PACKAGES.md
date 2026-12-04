# Shared frontend packages

Milo uses a single pnpm workspace. Packages are internal MIT-licensed implementation; the public extension bridge and compatibility entrypoints remain in sdk/typescript. Huly is an architectural reference, not a source dependency.

## Current migration (P01)

- `@milo-platform/theme`: canonical host color tokens and Tailwind theme mappings; preserve the existing palette and host layout rules.
- `@milo-platform/ui`: portable Button, Avatar, SearchInput and Segmented plus shared CSS and settings styles. SDK entrypoints delegate to these implementations without changing their public props.
- Fourteen independent shadcn groups live in `pkgs/ui/shadcn/`; the host keeps re-export entrypoints and aliases for existing imports. Shared class utilities and Tailwind menu/focus utilities also live in the package. Dialog, Command and Sonner still depend on host localization and remain in frontend until that dependency is injected. The extension fallback palette remains unchanged; host appearance still flows via the SDK bridge.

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

Next: separate localized host wrappers and verify P01, extract Workbench (P02), then adapt contribution models and data views. Build and verify Linux/Android and standalone Mail/Hello World through existing Taskfile/CI.

# Milo design system

## Component map

| UI | Canonical implementation | Consumers and audit findings |
| --- | --- | --- |
| Theme and density | `pkgs/theme/tokens.css`, Tailwind mappings in `styles.css`, isolated document base in `extension.css` | Workbench, Android and all four plugins. Mobile touch sizes and extension control sizes now share one scale. |
| Workbench controls | `pkgs/ui/shadcn` and `pkgs/ui/tailwind.css` | Desktop and Android use Bits UI for overlays and keyboard interaction. The button and input keep their existing variants. |
| Portable controls | `pkgs/ui/portable`, exposed through the existing SDK UI paths | Mail, Contacts, Drive, My Tasks and Hello World. Portable Button uses native attributes and a smaller variant set. Search, Segmented and Avatar can be bundled independently of the Workbench. FilterButton now uses that Button. |
| Forms and settings | `pkgs/ui/settings.css` and portable workspace styles | Workbench Settings and Mail share the settings layout. Native form fields in Mail and the directory plugins share their focus and border styles. |
| Data presentation | `pkgs/view` lists, table, filters, page status, pagination and board | Mail, Contacts, Drive and My Tasks consume shared views. Logger uses DataTable and system views use native lists. Plugin editors still own their fetch, failure and retry UI. |
| Workbench layout | `pkgs/workbench` desktop shell and mobile primitives, `frontend` for platform composition | Desktop and Android share navigation state and editor contracts. PaneForge, window controls, touch navigation and safe-area handling retain their platform geometry. `mobile/` supplies native capabilities and bundle registration. |
| Appearance boundary | `pkgs/theme/appearance.ts`, SDK `onAppearance`, host frame serializer | Linux extension frames receive resolved theme, locale, density and allowlisted colors. Android trusted bundles inherit the host document and use the same domain components. |

The audit found both native plugin dialogs and Bits UI overlays, several plugin-specific action rows and status messages, and Mail SVGs that still use their own paths. The Workbench root export is exercised by the runtime test and the app uses the narrower subpaths. Keep public SDK exports and lazy Workbench entrypoints available to their consumers. Sonner now uses the platform theme supplied by Milo, with a system fallback for independent use. This removed Mode Watcher from the shared UI dependencies. [shadcn-svelte Button](https://shadcn-svelte.com/docs/components/button) · [Dialog](https://shadcn-svelte.com/docs/components/dialog) · [Tooltip](https://shadcn-svelte.com/docs/components/tooltip)

## Using the tokens

Use semantic surfaces and text colors, including `background`, `popover`, `muted` and `sidebar`. Use `accent` for hover, `pressed` for active controls and `selection` with `selection-foreground` for persistent selection. Use the status roles for feedback. The existing Carbon colors and warning tones remain the source values. Prefer Tailwind mappings in shadcn components and CSS custom properties in portable styles. Use the named geometry and layers for Workbench chrome, overlays, resize handles and thin scrollbars.

Use the system sans-serif stack. The compact baseline is 13 CSS pixels, with shared caption, title and heading tokens for hierarchy. Use the spacing scale, role-based corner radii and one-pixel borders. Focus-visible uses the shared two-pixel outline and the semantic ring color. A control can choose the outset offset when an inset outline would obscure its contents.

| Density | Control | List row base | Toolbar control | Text | Icon |
| --- | ---: | ---: | ---: | ---: | ---: |
| `compact` | 28 px | 32 px | 28 px | 13 px | 16 px |
| `comfortable` | 36 px | 40 px | 36 px | 14 px | 16 px |
| `touch` | 48 px | 56 px | 48 px | 16 px | 20 px |

Set `data-density` at a document or surface boundary. Descendants inherit the control, row, toolbar, font and icon tokens. Desktop starts at compact and Android at touch, including portaled controls. Existing Workbench header, tabs and activity-bar dimensions stay fixed. Mail can scope the existing comfortable preference to its inbox on desktop. Android inherits touch control sizes and still honors Mail's taller comfortable rows. Multi-line message rows and explicit control size variants can exceed the base.

Use individual imports from `@lucide/svelte/icons`. Standard controls use the density icon size, navigation can use the larger navigation token, and stroke defaults to Lucide's 2. Icons inherit the control color through `currentColor`. Use the shared icon button sizing and give the button a localized accessible name. Mark internal decorative SVGs as hidden to assistive technology. Keep brand marks and the host's public extension icon IDs compatible.

Use 0, 80, 120 and 150 ms for instant, fast, normal and slow motion. The shared tooltip provider opens after 450 ms. Use color transitions on controls and opacity on floating surfaces. Preserve immediate interaction and use the reduced-motion tokens to eliminate those transitions when requested. Window and panel resizing stays direct.

## Extension compatibility

Bundle the theme document stylesheet with the public SDK styles for isolated UI. The SDK styles include theme defaults in a low-priority cascade layer for existing consumers. The host resolves light, dark or system appearance. SDK v1 retains its existing appearance and locale listeners and its original color tuple. The optional density field defaults to compact in the shared surface when an older host omits it. The host and SDK both validate the same appearance color allowlist. Android bundles inherit the host theme and density and keep local touch adaptations such as bottom sheets.

## Follow-up

| Stage | Work |
| --- | --- |
| UI03 | Align native and Bits UI button, field, select and checkbox recipes. Add a component matrix for focus, disabled and selected states. Review candidates for unused exports against lazy and SDK consumers. |
| UI04 | Consolidate overlays and action rows. Cover nested menus, dialog focus return and icon-only labels on Desktop and Android. Preserve native dialogs for isolated builds where they meet the interaction contract. |
| UI05 | Extend shared loading, empty and error presentation from paged lists to plugin editors, pickers and search results. |
| UI06 | Profile Mail status polling, which can currently trigger both density and page queries, and review effects that load data as surfaces become visible. |
| UI07 | Consolidate remaining plugin-specific form, list and SVG styles after comparing desktop and touch states. Measure the CSS emitted across lazy Android chunks. |
| UI08 | Run the final native Desktop and Android UI regression and accessibility checks. Repeat artifact and runtime measurements on equivalent builds. |

The `task perf` baseline on `eb138f3` recorded 87 frontend assets totaling 1,153,521 bytes, or 360,753 bytes in gzip. The UI01–UI02 frontend rebuild produced 87 assets totaling 1,175,449 bytes, or 365,459 bytes in gzip. The bundled SDK styles include compatibility defaults. These measurements cover asset size. Runtime CPU and memory remain to be profiled.

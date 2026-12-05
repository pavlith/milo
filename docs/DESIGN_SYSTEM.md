# Milo design system

## Component map

| Area | Canonical implementation |
| --- | --- |
| Theme | `@milo-platform/theme` owns semantic colors, foundations, density and appearance validation. The host uses `styles.css`, and isolated documents use `extension.css`. |
| Actions | `ui/button` provides Button for native buttons and links. Icon-only actions use the same Button with an icon size and a localized accessible name. |
| Forms | `ui/input`, `ui/search-input`, `ui/textarea`, `ui/checkbox`, `ui/select` and `ui/input-group`. SearchInput reuses Input and restores focus after clearing. |
| Composable widgets | Dialog, AlertDialog, Menubar, DropdownMenu, ContextMenu, Tooltip, Popover, Command, Switch, Tabs and Progress keep their existing APIs. Avatar and Segmented are shared natively. |
| Composition | `ui/toolbar`, `ui/section`, `ui/sidebar/navigation`, `ui/breadcrumbs`, `ui/form-field` and `ui/settings` provide shared layout and controls. |
| Local actions | `ui/action-menu` exports ActionMenu, ActionSheet and typed action groups; `ui/confirm-dialog` owns async confirmation. |
| Feedback and collections | `ui/empty-state`, `ui/error-state`, `ui/loading-state` and `ui/inline-status` share feedback. View owns PageStatus, collection layout, selection, filters, presenters and reactive pagination. |

Keep primitives in `pkgs/ui/src/components/<name>/`, compositions in `src/composites/` and feedback in `src/feedback/`. Expose reusable APIs through explicit package subpaths. Use native controls for platform keyboard, form and picker behavior. Use Bits UI where interaction needs managed focus, overlays, roving tab stops or widget state. Isolated extensions can use the native controls without loading Bits UI. Keep composed widget parts together and reuse existing parts before adding a new component.

### Control states

| Control | Contract |
| --- | --- |
| Button | Variants are `default` or its alias `primary`, `secondary`, `outline`, `ghost`, `destructive` and `link`. Sizes are `xs`, `sm`, `default`, `lg`, `icon`, `icon-xs`, `icon-sm` and `icon-lg`. Native buttons default to `type="button"`. Disabled controls block activation. `loading` also sets `aria-busy` and disables interaction. Use `aria-pressed` for toggle actions and `aria-expanded` for disclosures. |
| Icon-only Button | Supply `aria-label` or visually hidden text in the surface locale. The button sizes decorative icons from the density scale and supports `data-icon="inline-start"` and `data-icon="inline-end"` for icons with text. |
| Native fields | Input, Textarea and Select share border, background, font, focus-visible and invalid states. Use native names, labels, disabled state and value binding. Checkbox preserves native checked and indeterminate state. Give touch checkboxes an associated label that covers the row or provides an adequate tap area. |
| SearchInput | Supply the localized field and clear labels. The field accepts native search attributes and handlers. The caller owns query scheduling. |

The SDK Button adapter retains the outline default and its v1 props. The UI Button defaults to primary. See the [package entrypoints](PACKAGES.md).

## Shared compositions and views

- Toolbar provides wrapping groups, spacing, search and caller-provided overflow. Use `variant="chrome"` for fixed Workbench rails: it does not wrap or override explicit control sizes, and the caller owns horizontal overflow. Use localized names for groups and icon actions. SelectionToolbar in `view/selection-toolbar` composes it for bounded page selection and bulk actions; consumers own limits and selected keys.
- Use NavigationItem with native disclosure controls, SectionHeader for optional actions and counters, and Breadcrumbs for caller-owned navigation. Keep Workbench editor headers and plugin-specific actions distinct.
- FormField provides a generated control ID and label, description/error associations and required/disabled props. Spread the snippet's control attributes onto the actual native control. SettingsGroup and SettingsRow compose settings without owning persistence.
- ActionMenu and ActionSheet share local action descriptors, not a second registry. The native overlay dismisses before invoking an action and passes the original trigger to the callback. Use localized operation feedback via `onError`; ConfirmDialog keeps failed confirmations open, blocks repeated submissions and supports focus fallback when a trigger disappears. Preserve native modal semantics; do not claim a native overlay is an ARIA menu.
- Use LoadingState, ErrorState, EmptyState and InlineStatus with a single live message and caller-supplied retry/action snippets. PageStatus distinguishes initial loading, refresh, more, failure and empty/no-results. Keep loaded rows visible during refresh and pagination; use `paged.retry()` for the failed operation rather than resetting the collection. Callers with special scroll restoration can retain their refresh callback.
- DataTable uses native table semantics, caller-owned sorting and optional selection/actions, sticky headers and scroll ownership. TreeView remains a lazy disclosure forest. Board uses grouped cards and horizontal overflow, not drag-and-drop. MasterDetail responds to its own container, not the viewport. Keep selection stable by key and reconcile only against authoritative key sets.

Current consumers include the four first-party plugin lists, Mail and Contacts bulk actions, Drive breadcrumbs, Mail connection and settings forms, Contacts/My Tasks editors, and Logger feedback. Complete Workbench adoption in UI05 and remaining domain composition in UI06.

## Using the tokens

Use semantic surfaces and text colors, including `background`, `popover`, `muted` and `sidebar`. Use `accent` for hover, `pressed` for active controls and `selection` with `selection-foreground` for persistent selection. Use the status roles for feedback. The existing Carbon colors and warning tones remain the source values. Use Tailwind semantic mappings in utility classes and the same CSS custom properties in shared native recipes. Use the named geometry and layers for Workbench chrome, overlays, resize handles and thin scrollbars.

Use the system sans-serif stack. The compact baseline is 13 CSS pixels, with shared caption, title and heading tokens for hierarchy. Use the spacing scale, role-based corner radii and one-pixel borders. Focus-visible uses the shared two-pixel outline and the semantic ring color. A control can choose the outset offset when an inset outline would obscure its contents.

| Density | Control | List row base | Toolbar control | Text | Icon |
| --- | ---: | ---: | ---: | ---: | ---: |
| `compact` | 28 px | 32 px | 28 px | 13 px | 16 px |
| `comfortable` | 36 px | 40 px | 36 px | 14 px | 16 px |
| `touch` | 48 px | 56 px | 48 px | 16 px | 20 px |

Set `data-density` at a document or surface boundary. Descendants inherit the control, row, toolbar, font and icon tokens. Desktop starts at compact and Android at touch, including portaled controls. Existing Workbench header, tabs and activity-bar dimensions stay fixed. Mail can scope the existing comfortable preference to its inbox on desktop. Android inherits touch control sizes and still honors Mail's taller comfortable rows. Multi-line message rows and explicit control size variants can exceed the base.

Use individual imports from `@lucide/svelte/icons`. Standard controls use the density icon size, navigation can use the larger navigation token, and stroke defaults to Lucide's 2. Icons inherit the control color through `currentColor`. Use the shared icon button sizing and give the button a localized accessible name. Mark internal decorative SVGs as hidden to assistive technology. Keep brand marks and the host's public extension icon IDs compatible.

Use 0, 80, 120 and 150 ms for instant, fast, normal and slow motion. The shared tooltip provider opens after 450 ms. Use color transitions on controls and opacity on floating surfaces. Preserve immediate interaction and use the reduced-motion tokens to eliminate those transitions when requested. Window and panel resizing stays direct.

## Styles and extension compatibility

Load the theme and `ui/controls.css` once per document. Control recipes live in the CSS components layer, so layout utilities and domain styles can refine their geometry. Load `ui/workspace.css` for shared extension page layout, `ui/settings.css` for settings layout and `ui/tailwind.css` for Workbench menu, overlay and scrollbar utilities. The Workbench imports shared styles centrally. Standalone extensions import the styles their documents use. Shared plugin styles contain domain-specific rules and travel with the same components to Android.

SDK v1 retains its public UI and CSS paths, appearance and locale listeners, and original color tuple. Its compatibility styles supply tokens in the low-priority `milo-ui-defaults` layer. The host resolves light, dark or system appearance. The SDK and host validate the same appearance color allowlist. The shared SDK surface defaults to compact when the host omits density. Android trusts the bundled adapters and provides appearance through the common document. [Extension contract](EXTENSIONS.md)

UI01–UI02 baseline on `8a1f1f2` measured 87 Workbench assets, 1,175,449 bytes raw and 365,459 bytes gzip. See the [roadmap](ROADMAP.md) for UI03 verification and the UI04–UI08 scope.

# Milo design system

## Component map

| Area | Canonical implementation |
| --- | --- |
| Theme | `@milo-platform/theme` owns semantic colors, foundations, density and appearance validation. The host uses `styles.css`, and isolated documents use `plugin.css`. |
| Actions | `ui/button` provides Button for native buttons and links. Icon-only actions use the same Button with an icon size and a localized accessible name. |
| Forms | `ui/input`, `ui/search-input`, `ui/textarea`, `ui/checkbox` and `ui/select`. SearchInput reuses Input and restores focus after clearing. Command and AI Prompt Input compose the internal Input Group. |
| Composable widgets | Dialog, AlertDialog, Menubar, DropdownMenu, ContextMenu, Tooltip, Popover, Command, Switch, Tabs and Progress keep their existing APIs. Avatar and Segmented are shared natively. |
| Composition | `ui/toolbar`, `ui/section`, `ui/sidebar/navigation`, `ui/breadcrumbs`, `ui/form-field` and `ui/settings` provide shared layout and controls. |
| Local actions | `ui/action-menu` exports ActionMenu, ActionSheet and typed action groups; `ui/confirm-dialog` owns async confirmation. |
| Feedback and collections | `ui/empty-state`, `ui/error-state`, `ui/loading-state` and `ui/inline-status` share feedback. View owns PageStatus, collection layout, selection, filters, presenters and reactive pagination. |

Keep primitives in `pkgs/ui/src/components/<name>/`, compositions in `src/composites/` and feedback in `src/feedback/`. Expose reusable APIs through explicit package subpaths. Use native controls for platform keyboard, form and picker behavior. Use Bits UI where interaction needs managed focus, overlays, roving tab stops or widget state. Isolated plugins can use the native controls without loading Bits UI. Keep composed widget parts together and reuse existing parts before adding a new component.

### Control states

| Control | Contract |
| --- | --- |
| Button | Variants are `default` or its alias `primary`, `secondary`, `outline`, `ghost`, `destructive` and `link`. Sizes are `xs`, `sm`, `default`, `lg`, `icon`, `icon-xs`, `icon-sm` and `icon-lg`. Native buttons default to `type="button"`. Disabled controls block activation. `loading` also sets `aria-busy` and disables interaction. Use `aria-pressed` for toggle actions and `aria-expanded` for disclosures. |
| Icon-only Button | Supply `aria-label` or visually hidden text in the surface locale. The button sizes decorative icons from the density scale and supports `data-icon="inline-start"` and `data-icon="inline-end"` for icons with text. |
| Native fields | Input, Textarea and Select share border, background, font, focus-visible and invalid states. Use native names, labels, disabled state and value binding. Checkbox preserves native checked and indeterminate state. Give touch checkboxes an associated label that covers the row or provides an adequate tap area. |
| SearchInput | Supply the localized field and clear labels. The field accepts native search attributes and handlers. The caller owns query scheduling. |

The canonical UI Button defaults to primary. Specify `variant="outline"` for secondary actions. See the [package entrypoints](PACKAGES.md).

## Shared compositions and views

Use functional types for data and capabilities, variants for appearance and independent attributes for interactive state. For example, a navigation item can be selected and focus-visible while its container uses compact density. Use named colors, spacing and type tokens for plugin CSS where shared controls and variants already define the recipe.

For paginated workspaces, build a `CollectionView` from the plugin SDK. Compose its toolbar using the shared Toolbar and SearchInput, and use the domain’s paged state and keyed list, table or board. `CollectionView` handles feedback order and the load-more action. Place search input where its query scope is clear. Use `ResourcePicker` for resource-type discovery, cursor pages, and selection, and `ObjectSearchBox` for inline and popover object search. Both use the shared cancellable pagination state and keyed result lists. Keep global and command search in the Workbench Command Center.

On desktop, Contacts, Drive, Mail and My Tasks use a persistent DirectoryToolbar above the results for search, filters and directory actions. Table headers own column sorting and optional selection controls. In selection mode, activating a resource name toggles that resource. The bulk toolbar shows how many loaded results its select action will pick within the limit and provides separate controls to clear the selection and exit the mode. CollectionView accepts an empty-state action for cases such as resetting filters from the results pane.


- Toolbar provides wrapping groups, spacing, search and caller-provided overflow. Use `variant="chrome"` for fixed Workbench rails: it does not wrap or override explicit control sizes, and the caller owns horizontal overflow. Use localized names for groups and icon actions. Opt into `keyboard` for toolbar action navigation; `orientation="vertical"` changes its layout and arrow keys. Editing controls and nested toolbars retain their own keys. `ActionBar` in the same entrypoint renders typed actions with caller-owned execution and shortcuts. SelectionToolbar in `view/selection-toolbar` composes it for bounded page selection and bulk actions; consumers own limits and selected keys.
- Use NavigationItem with native disclosure controls, SectionHeader for optional actions and counters, and Breadcrumbs for caller-owned navigation. Keep Workbench editor headers and plugin-specific actions distinct.
- FormField provides a generated control ID and label, description/error associations and required/disabled props. Spread the snippet's control attributes onto the actual native control. SettingsGroup and SettingsRow compose settings without owning persistence.
- ActionMenu and ActionSheet share local action descriptors, not a second registry. The native overlay dismisses before invoking an action and passes the original trigger to the callback. Use localized operation feedback via `onError`; ConfirmDialog keeps failed confirmations open, blocks repeated submissions and supports focus fallback when a trigger disappears. Preserve native modal semantics; do not claim a native overlay is an ARIA menu.
- Use LoadingState, ErrorState, EmptyState and InlineStatus with a single live message and caller-supplied retry/action snippets. PageStatus distinguishes initial loading, refresh, more, failure and empty/no-results. Keep loaded rows visible during refresh and pagination; use `paged.retry()` for the failed operation rather than resetting the collection. Callers with special scroll restoration can retain their refresh callback.
- Compose DataTable with TableToolbar and ColumnManager. Give each desktop table a stable ID for its SDK column and sort preferences. DataTable supports caller-owned sorting and selection, shared page feedback and pagination. Use typed cell snippets with the shared text, date, badge, entity and action presenters. Keep selection stable by key and reconcile against authoritative key sets.

Current consumers include the four first-party plugin lists, Mail and Contacts bulk actions, Drive breadcrumbs, Mail connection and settings forms, Contacts/My Tasks editors, and Logger feedback. Complete Workbench adoption in UI05 and remaining domain composition in UI06.

### Declarative forms

Import the Temphia-derived helpers from `@milo-platform/ui/form-field`. The MIT notice lives beside the implementation in `Temphia-LICENSE`. Give each field a stable ID and a default. Use a TypeScript discriminant for custom editors. The following example accepts a localized label dictionary and a write function from the caller.

```svelte
<script lang="ts">
    import { untrack } from "svelte";
    import { FormFields, ModalForm, createForm } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";

    type Draft = { title: string; note: string };
    let { initial, write, labels, locale }: {
        initial: Partial<Draft>;
        write: (patch: Partial<Draft>) => Promise<void>;
        labels: Record<"title" | "note" | "hint" | "save" | "cancel" | "failure", string>;
        locale: "en" | "ru";
    } = $props();
    const fields = $derived([
        { id: "title", name: labels.title, defaultValue: "", required: true, kind: "text" },
        { id: "note", name: labels.note, defaultValue: "", hint: labels.hint, kind: "note",
          visible: (values: Record<string, string>) => !!values.title.trim() },
    ] as const);
    const form = $state(untrack(() => createForm<Draft>(fields, initial, "explicit", write, locale)));
</script>

<ModalForm variant="settings" busy={form.saving} disabled={!form.dirty() || form.saving}
    saveLabel={labels.save} cancelLabel={labels.cancel} cancel={() => form.reset()}
    submit={event => { event.preventDefault(); void form.save(); }}>
    <FormFields {fields} values={form.values} errors={form.errors()} saving={form.saving}>
        {#snippet children(field, control)}
            {#if field.kind === "note"}
                <textarea {...control} bind:value={form.values.note}></textarea>
            {:else}
                <Input {...control} bind:value={form.values.title} />
            {/if}
        {/snippet}
    </FormFields>
    {#snippet feedback()}
        {#if form.failed}<p role="alert">{labels.failure}</p>{/if}
    {/snippet}
</ModalForm>
```

Use one draft per editing session. Values must be JSON data. `formDefaults` projects known keys, including explicit false, zero and empty values. `visible(values)` and `disabled(values)` keep inactive drafts out of validation and patches. A validator returns a localized error or undefined. Supply `requiredMessage` to customize the built-in required error. Propagate `loading`, `saving` and `disabled` to the fields. Spread the control attributes onto the focusable element so labels, hints and errors stay associated.

For immediate writes, pass `"immediate"` to `createForm` and call `form.change("title", value)` from the control's change handler. A failed write leaves the previous baseline intact. Retry with `form.save("title")` or restore the baseline with `form.reset()`. In explicit mode, bind draft values or use `change`, then call `save()` once. The caller merges the patch when a service needs a complete snapshot. Keep secrets in the dedicated credential flow.

`ModalForm variant="settings"` provides SettingsContent and a fixed footer. Place SettingsGroup directly inside it. A page with independent immediate controls uses one SettingsContent with SettingsChoice, SettingsToggle and SettingsRow. Use the feedback snippet for row errors and the after snippet for reset. Embedded forms in a longer settings page can use `milo-settings-form-actions` on their own action toolbar.

### AI Elements

Use `@milo-platform/ui/audio` for playback, recording controls, device selection, input level and waveform. In AI Assistant, VoiceButton sits beside dictation inside PromptInput. VoiceSession puts a compact status, transcript preview and microphone controls above the composer. It preserves the existing Confirmation card for approvals. Status text identifies the state independently of the waveform and the waveform respects reduced motion.

Use `@milo-platform/ui/ai` for shared Chat, Message/Bubble, PromptInput, Confirmation, ToolTrace and Plan compositions. Plan cards render proposed steps; preparing an Agent draft never starts execution. The upstream shadcn-svelte primitives are MIT-licensed and adapted to Milo theme tokens; application code supplies text, state and callbacks. Keep tool execution, approvals, model configuration and persistence outside the UI package. See [AI assistant](stages/desktop/agent.md#ai02--shared-ai-elements).

### Bottom panel composition

The Workbench owns the tab rail, toolbar slot, resize, maximize and close behavior. Output, Tasks and Transfers use the full-width `@milo-platform/view/table` DataTable with `variant="panel"` and sticky headings, plus inset `PanelFeedback` for loading, errors and empty results. The panel variant uses density tokens for text, heading height and checkbox size. Cells are vertically centered, and the selection column centers its checkbox horizontally. Consumers supply columns, filtered rows, selection and actions. Use `OperationStatus` and `Progress` in cells for operation state and progress. Completed and succeeded share the same status presentation. Output uses monospace for log values and manages follow mode in its scroll container.

Use `PanelToolbar`, `PanelFilter` and `PanelAction` from `@milo-platform/ui/panel` for wrapping compact controls, accessible filter labels and consistent icon or text actions. Isolated plugin panels render the same toolbar surface inside their document. Trusted panels render into the Workbench toolbar slot.

Desktop panel toolbars use SearchInput for text filters. Search, native select triggers and toolbar actions share the toolbar control height. Select triggers truncate long labels before the arrow and use the platform's native picker. Workbench menu rows start at 24 CSS px in compact density and 32 px in comfortable density, and grow for wrapped text.

The desktop Notification Center uses the Status Bar button style for its bell. Its popover reuses PanelToolbar, PanelFilter, PanelAction and PanelFeedback. Use Segmented for the read filter and keep notification details and their actions together in a scrollable ListView below the toolbar.

### Sidebar and modal composition

Use SidebarHeader for container and pane geometry. Put the title or disclosure at the start and Refresh, Create and overflow controls at the end. Use SidebarIconAction for compact buttons and SidebarActionMenu for ordered, keyboard-operable menus. Reveal hover/focus controls through their own header or row. Keep their space reserved and keep busy controls visible.

Use PrimarySidebar and SidebarMenu from `ui/sidebar/navigation` for desktop plugin navigation. NavigationItem provides selected rows, expandable sections, shared indentation, counters and badge snippets. Row actions reserve their width, reveal on hover or focus and can populate the row's ContextMenu. Use SidebarFeedback for loading, empty, retry and pagination. All first-party desktop navigation views persist the same selected/expanded/scrollTop contract through `view/layout`; restore the initial scroll only after rendering and ignore earlier scroll events. The Workbench owns view titles and Create/Refresh/overflow actions; plugins own domain navigation, row actions and resource selection.

Use `EntityDetails` from `view/presentation` for Secondary Sidebar inspectors. The shared viewport handles cancellation, loading, empty, retry and data refresh. Keep the same resource visible during refresh; reset scroll when the resource changes. Use `ContentHeader variant="inspector"` for resource identity (icon/avatar, title, optional status and compact icon actions) and `PropertySection` with stacked `PropertyList` for attributes. The focused editor group owns the inspector context. A collection can publish one loaded selected resource via SDK `setViewSelection`; clear the override on multi-selection, deselection or disposal (the host falls back to the editor resource). Navigation stays tied to the editor destination, not the inspector override. Subscribe to host Refresh and durable data-change events; keep collapsed branches lazy. Use the same `latestRequest` guard for asynchronous navigation and leave the Workbench responsible for Create and Refresh. Keep domain sections and actions specific to the resource; do not duplicate the Workbench title or provide a second navigation tree. Inspector inset, section gap and identity size are shared density tokens. At narrow pane widths, the identity wraps and actions take a separate row instead of squeezing the title. The Sidebar Playground pairs actual navigation and inspector components at 160, 200, 240 and 320 CSS px, with the global theme and density controls; use the four resource examples and empty/error fixtures for visual review.

Use `ui/modal-dialog` (inside Dialog.Root) for desktop settings and contributed editor dialogs. It provides the same ModalHeader, accessible title, compact close button, surface styling and viewport-bounded geometry. Use `sm` (28rem) for compact forms, `md` (42rem) for editors and `lg` (60rem) for settings. Keep the content height caller-owned: settings and regular contributed editors have a stable viewport-capped height (regular editor body: 36rem, capped at 75dvh). Compact contributed dialogs may still report their intrinsic height, capped at 65dvh. Pass `requestClose` for controlled contributions so header dismissal uses the Workbench lifecycle, including dirty-close confirmation and pending-save protection.

Inside isolated plugin documents, use embedded ModalLayout without an additional Dialog.Root. ModalForm composes ModalBody and ModalFooter; only ModalBody scrolls, and the footer keeps Cancel and Save or Create in view as fields grow. The SDK supplies a definite iframe viewport for dialog documents using embedded ModalLayout or ModalForm; legacy plugin documents and non-dialog surfaces retain their page scroll. Use the intrinsic body-content wrapper for compact dialog height reporting. Move focus to a newly added input or an adjacent input after removal, scrolling only as far as necessary. Disable submission for invalid or pending forms. Keep the form and its error visible after failure. Use AlertDialog for host confirmations and the native ConfirmDialog for isolated local operations.

For desktop system settings and plugin management, compose SettingsContent (a single responsive scroll viewport) with SettingsGroup and SettingsRow. Keep navigation, search and the current section header outside the scroll viewport. Group language and notifications before diagnostics. Show pending and failed edits at their own row; leave failed destructive confirmations open for retry. Keep plugin-specific technical metadata collapsed by default, with primary actions visible. Existing mobile and embedded plugin settings retain their own layout.

Keep the current plugin document mounted while showing desktop settings search results so its in-progress form survives clearing the query. SettingsChoice and SettingsToggle accept row feedback for pending writes and retries. SettingsAccount keeps identity, status and primary actions together and can disclose technical settings. Use ColumnControls for column visibility and ordering when persistence belongs to the provider, as in Drive settings. ColumnManager uses the same controls in table popovers.

For read-only resource dialogs, use the same embedded ModalLayout, ModalBody and ModalFooter as editors. Keep the primary action and Close visible. Contacts uses one resource dialog for details, its edit form and duplicate comparison; a successful edit reloads the card, and cancelling a dirty edit uses ConfirmDialog before returning. Report loading, missing resources and errors with shared feedback. ModalForm accepts optional footer feedback for failed submissions and validation summaries, so it remains visible when a long form is scrolled.

## Using the tokens

Use semantic surfaces and text colors, including `background`, `popover`, `muted` and `sidebar`. Use `accent` for hover, `pressed` for active controls and `selection` with `selection-foreground` for persistent selection. Use the status roles for feedback. Use the existing light and dark palette values from the theme package. Use Tailwind semantic mappings in utility classes and the same CSS custom properties in shared native recipes. Use the named geometry and layers for Workbench chrome, overlays, resize handles and thin scrollbars.

Use the system sans-serif stack. The compact baseline is 13 CSS pixels, with shared caption, title and heading tokens for hierarchy. Use the spacing scale, role-based corner radii and one-pixel borders. Focus-visible uses the shared two-pixel outline and the semantic ring color. A control can choose the outset offset when an inset outline would obscure its contents.

| Density | Control | List row base | Toolbar control | Text | Icon |
| --- | ---: | ---: | ---: | ---: | ---: |
| `compact` | 28 px | 32 px | 28 px | 13 px | 16 px |
| `comfortable` | 36 px | 40 px | 36 px | 14 px | 16 px |
| `touch` | 48 px | 56 px | 48 px | 16 px | 20 px |

Set `data-density` at a document or surface boundary. Descendants inherit the control, row, toolbar, font and icon tokens. Desktop starts at compact and Android at touch, including portaled controls. Existing Workbench header, tabs and activity-bar dimensions stay fixed. Mail can scope the existing comfortable preference to its inbox on desktop. Android inherits touch control sizes and still honors Mail's taller comfortable rows. Multi-line message rows and explicit control size variants can exceed the base.

Use individual imports from `@lucide/svelte/icons`. Standard controls use the density icon size, navigation can use the larger navigation token, and stroke defaults to Lucide's 2. Icons inherit the control color through `currentColor`. Use the shared icon button sizing and give the button a localized accessible name. Mark internal decorative SVGs as hidden to assistive technology. Keep brand marks and the host's public plugin icon IDs compatible.

Use 0, 80, 120 and 150 ms for instant, fast, normal and slow motion. The shared tooltip provider opens after 450 ms. Use color transitions on controls and opacity on floating surfaces. Preserve immediate interaction and use the reduced-motion tokens to eliminate those transitions when requested. Window and panel resizing stays direct.

## Styles and plugin compatibility

Load the theme and `ui/controls.css` once per document. Control recipes live in the CSS components layer, so layout utilities and domain styles can refine their geometry. Load `ui/workspace.css` for shared plugin page layout, `ui/settings.css` for settings layout and `ui/tailwind.css` for Workbench menu, overlay and scrollbar utilities. The Workbench imports shared styles centrally. Standalone plugins import Tailwind followed by `@milo-platform/ui/plugin.css`, which bundles these shared styles and declares shared UI source directories for utility generation. Plugin-specific styles and sources follow that entrypoint. Shared plugin styles contain domain-specific rules and travel with the same components to Android.

The SDK owns the bridge, appearance and locale listeners, and color tuple. Controls and styles are imported directly from `@milo-platform/ui` and `@milo-platform/theme`; there are no duplicate SDK control or stylesheet entrypoints. The host resolves light, dark or system appearance. The SDK and host validate the same appearance color allowlist. The shared SDK surface defaults to compact when the host omits density. Android trusts the bundled adapters and provides appearance through the common document. [Plugin contract](PLUGINS.md)

UI01–UI02 baseline on `8a1f1f2` measured 87 Workbench assets, 1,175,449 bytes raw and 365,459 bytes gzip. See the [roadmap](ROADMAP.md) for UI03 verification and the UI04–UI08 scope.


## Development playground and UI08 acceptance

Run `task ui:playground` and open `http://127.0.0.1:9245/playground.html` (or the configured Vite port). This separate development HTML entry uses the actual UI and View packages, without Go bindings, native runtime or plugin sessions. The default production entry remains `index.html`. The examples use synthetic data and English fixture labels only; they are not shipped as a user-facing settings page.

Exercise Light/Dark, Compact/Comfortable/Touch, available width and 320/360/412/768 px preview widths. The Files sidebar fixture covers Refresh, Create, inline and overflow actions, truncation, selection and a contributed modal form. Check form labels, required/invalid states, disabled/loading actions, search clear and focus, confirmation success/failure, menu focus recovery, lists, tables and boards. Use the 1,000-row list scenario for manual profiling. Width presets constrain the fixture, not the browser viewport: also resize the actual browser viewport for media-query and overlay checks.

### Performance measurements

Use clean, equivalent builds at the baseline and current revisions with the same toolchain, architecture and build settings. `node tools/perf.mjs > /tmp/milo-current.json` reports existing artifacts, source counts, JS/CSS raw and gzip totals and the ten largest frontend assets. It does not establish that artifacts match HEAD. Rebuild before recording each report. Compare saved reports with `task perf:compare BASELINE=/tmp/milo-baseline.json CURRENT=/tmp/milo-current.json`. Old reports remain comparable for total size even if their type breakdown is absent.

For Linux runtime measurements use `task perf PID=<milo-pid> SECONDS=30` in the same workload on X11 and Wayland. Record startup time separately, along with RSS/PSS and CPU sample limitations. On Android measure startup, scrolling, memory and keyboard behavior on the same device and APK configuration. A browser fixture is not a substitute for native performance.

### Final acceptance matrix

- Run the full Linux and Android CI once after the UI08 implementation batch; include standalone plugin packages, SDKs, frontend diagnostics/tests, Go tests and localization.
- Test keyboard-only Workbench navigation, editor split/close, command search, settings, overlay focus and busy/error recovery. Check contrast and reduced motion.
- Check every first-party plugin on Linux and Android, including Mail compose and folder actions, Contacts group deletion, Drive transfer/history and My Tasks editor/subtasks.
- Check actual viewport widths 320/360/412/768 CSS px, tablet/landscape, native Back, system bars, touch targets and software keyboard. Use assistive technology for screen-reader acceptance.
- Record actual CI runs, browser/device evidence and performance deltas before declaring the UI stages verified. Source-level assertions do not establish native accessibility or performance.

`ui/command` exports `CommandPicker` for modal pickers with caller-owned filtering and stable `keyOf` identities. Supply localized title, close/input/list labels and empty text; selection and closing after selection belong to the caller. It composes the shared Command primitives and ModalDialog, including modal focus restoration.

`ui/editor-tabs` composes Tabs with a scrollable editor tab strip and a separate action toolbar. Provide stable keys independent of resource titles, localized labels, and host close decisions. `wrapTab` adds context menus; `renderLabel` supplies resource icons/text. The content region stays mounted across tab selection so hosts can retain editor view state. Dirty markers are presentation; save/discard permissions and editor disposal belong to the host.

IDE selects shell and editor themes separately and uses shared density/font tokens. `UIStyleScope.density` passes the owning density into portalled UI. Theme loaders belong to the shared ThemeRegistry; hosts own theme persistence and lifecycle. Monaco uses one page-global palette: the last focused IDE owns it, with fallback on disposal. Shell palettes remain scoped. See [IDE05](stages/desktop/ide.md#ide05--theme-foundation-in-progress) for limits and acceptance.

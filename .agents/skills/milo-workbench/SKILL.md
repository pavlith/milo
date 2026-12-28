---
name: milo-workbench
description: Use for Svelte and TypeScript changes to the Workbench, editors, layout, navigation, contributions, or shared desktop and mobile UI.
---

# Milo Workbench

Read the affected region or lifecycle section before editing. [Workbench contract](../../../docs/WORKBENCH.md)

- Follow nearby Svelte 5 rune and strict TypeScript patterns. Compose existing [shadcn-svelte primitives](../../../pkgs/ui/src/components/) before adding custom UI. Use the semantic tokens in [theme tokens](../../../pkgs/theme/src/tokens.css) and existing Lucide icon sizing. Follow the [locale dictionaries](../../../frontend/src/locale/) for visible strings.
- Follow the existing [desktop shell components](../../../pkgs/ide/src/desktop/components/) for panes, sidebars and menus and the [Command Center](../../../pkgs/ide/src/desktop/components/command.svelte) for search and command routing. Reuse [editor lifecycle and registry](../../../pkgs/ide/src/runtime/editors/) for focus, lazy loading, dirty-close and disposal.
- Use the [contribution registry](../../../pkgs/ide/src/runtime/contributions.ts) for owner-scoped registration and cleanup. Register desktop views through the existing registry and render them with [shared sidebar parts](../../../docs/WORKBENCH.md#view-containers). Preserve the frozen Android code.
- Reuse the [shared composition and view contracts](../../../docs/DESIGN_SYSTEM.md#shared-compositions-and-views) before building local action rows, feedback, forms, confirmation dialogs or collection layouts. Compose paginated plugin results with SDK `CollectionView`. Keep local actions separate from the Workbench registry and use caller-owned pagination, sorting and selection.
- Keep platform-neutral state and registries in `pkgs/ide/src/runtime`, shared presentation in its `src/shared`, and canonical desktop components in its `src/desktop`. The file-oriented `src/lib` is a host adapter to the same shell and editor presentation. Frozen mobile presentation/navigation remains in `pkgs/workbench/src/mobile`. Use package exports rather than physical source paths across package boundaries.
- Preserve responsive overflow and keyboard focus. Follow lazy-loading and visibility-scoped subscription patterns, and avoid recomputing hidden UI state. Check functional changes in the affected layout and shell wherever interaction is part of acceptance.
- Run `task frontend:check` and `task frontend:test` or let `task ai:check` select them. Iterate on a specific [frontend test](../../../frontend/tests/) with `pnpm -C frontend exec node --test tests/FILE.test.mjs`. Verify Linux Desktop interactions. Android UI development and verification are frozen.
- Use the shared `language`, `t` and Intl helpers. Add English and Russian strings together and keep plugin metadata out of the Core dictionaries. Run `task i18n:check`.

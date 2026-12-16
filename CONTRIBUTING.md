# Contributing to Milo

Read the [architecture](./docs/ARCHITECTURE.md) and the acceptance criteria for the stage you are working on. Discuss major features in an issue or discussion before implementing them. Keep domain features in independent plugins and keep the Workbench reusable. [Roadmap](./docs/ROADMAP.md)

- Use the checked-in pnpm lockfile and the tool versions in the [README](./README.md). Use the root Taskfile (`task --list`) for development, checks and builds. Start with `task ai:check` and run additional checks required by the affected stage or platform. Use `task fmt` for whole-project formatting or format changed files with the underlying tools for narrow changes.
- Use semantic color, size and density tokens from `@milo-platform/theme` and the shared components from UI and View. Keep Workbench state operations independent of UI effects and show feedback in the calling component.
- Use the workspace catalog for shared dependency versions. Update the root lockfile with the pinned pnpm version and verify it with `task deps`.
- Add English and Russian translations for new Core and Workbench strings in `frontend/src/locale/`. First-party plugins maintain both translations in their own dictionaries. Run `task i18n:check`.
- Regenerate and review the checked-in Wails bindings when the host API or event types change. Keep those bindings inside the trusted Workbench.
- Update the affected documentation with contract and behavior changes. Record the checks actually run and any limitations in the roadmap at stage completion. Preserve license notices and upstream credits.

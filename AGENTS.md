# Working in Milo

Use `dev` for development and `main` for stable releases. Check the branch and working tree before editing. Preserve unrelated changes and keep patches focused on the requested outcome. Follow [CONTRIBUTING.md](CONTRIBUTING.md) for project conventions.

- `desktop/` composes the Wails desktop host, `core/` owns platform-neutral lifecycle and core services, and `services/` implements built-in services.
- `frontend/` contains the host composition, service-specific UI and native adapters for desktop and mobile. The host bridge lives in `frontend/bindings/`.
- `pkgs/` owns reusable TypeScript/Svelte implementation. Keep packages independent of `frontend/`, native bindings, and domain plugins. The SDK preserves public plugin entrypoints.
- `sdk/` owns public Go and TypeScript plugin contracts. Keep application internals out of the SDK and domain features in `plugins/`.
- `host_android.go` and `mobile/` adapt the shared runtime to Android. `wails.yaml`, `build/`, and `.github/` own packaging and CI.

Linux Desktop is the active target. Android development and parity work are frozen. Preserve the existing mobile implementation and leave Android CI available through manual dispatch. Desktop work uses the Linux verification path.

Treat the current code as the first public release: remove pre-release compatibility paths rather than preserving obsolete schemas, API aliases or duplicate implementations. Keep current data-integrity checks, crash recovery, security boundaries and the versioned infrastructure needed for future public upgrades. Do not silently delete or overwrite existing profiles; incompatible pre-release databases must fail safely.

The root pnpm workspace owns the lockfile and dependency installation. Use `workspace:*` for internal TypeScript package dependencies and `catalog:` for shared external versions in `pnpm-workspace.yaml`. Declare every direct dependency in its consuming package. The first-party plugins share their isolated builds and packaging through `build/plugins/`.

Use the [Taskfile](Taskfile.yml) as the development entry point. Start with `task ai:context` or `task ai:status` when you need orientation. Follow the [roadmap](docs/ROADMAP.md) to the relevant stage and the [documentation index](docs/README.md) to the contract you are changing.

Load only the [local skills](.agents/skills/) relevant to the task. Reuse existing components, services, and architectural patterns. Read the smallest relevant set of source and documentation. Skip routine exploration of generated bindings, dependencies, caches, artifacts, and lockfiles. Open them when the task needs the generated contract, package resolution, or build output.

Milo supports English and Russian. Add both translations for every new user-facing Core or Workbench string. Plugins own their dictionaries, and first-party plugins require both languages. Reuse the existing translation helpers for UI strings. Use the existing lightweight helpers without adding a localization framework. [Plugin localization](docs/PLUGINS.md#localizing-a-plugin)

Choose the smallest verification that covers the change and its affected consumers. `task ai:check` selects checks from the Git diff, with `BASE` available for committed work. Expand coverage when a shared contract or platform boundary changes. Record actual verification and remaining work with stage updates. Keep implementation reports concise. [Codex workflow and baseline](docs/DEVELOPMENT.md)

# AR01 — Repository architecture and workspace unification

Status: AR01a inventory and migration design; AR01b–AR01l pending.
Audit baseline: `7b8be9e227dd362a5fcca3f527bd3bfac74d9fe4`. No runtime files have been moved or tested at this stage.

## Target layout

| Existing path | Destination | Role |
| --- | --- | --- |
| `sdk/go` | `services/plugin-sdk` | Independent public Go plugin SDK |
| `sdk/typescript` | `pkgs/plugin-ui` | Public TypeScript plugin API |
| `desktop` | `services/desktop` | Wails desktop host composition |
| `mobile` | `services/mobile` | Android platform adapters |
| `frontend` | `pkgs/frontend` | Private Svelte application composition |
| `tools` | `pkgs/tools` | Private developer tooling package |

Keep `core/`, `plugins/`, `build/` and root entrypoints. Plugin-local frontend and mobile directories are not root moves. The SDK remains an independent Go module without Wails or host implementation dependencies. Keep the Go package name `milo` and npm names `@milo-platform/plugin-ui` and `@milo-platform/frontend`; adopt `@milo-platform/tools` for the private tools package. No legacy forwarding packages, symlinks, duplicated generated bindings or dependency upgrades.

## Inventory and migration sequence

1. **AR01b — Go SDK.** Move the complete module, rename its module path to `github.com/pavlith/milo/services/plugin-sdk`, update imports, all first-party plugin and root go.mod require/replace directives, tooling, examples and tests. Preserve wire contracts and package names. Test the independent SDK and each plugin module.
2. **AR01c — TypeScript SDK.** Move all files to pkgs/plugin-ui; preserve package name, exports, internal import maps and workspace dependencies. Update direct path aliases, Tailwind sources, test imports and lockfile importer paths.
3. **AR01d — Native hosts.** Move desktop and mobile, including bundled Android sources and icons. Update Go imports, build tags, go:embed paths where applicable, Wails configuration, Android and Linux build scripts. Preserve persisted paths, application identity, icon installation and native capability semantics.
4. **AR01e — Application frontend.** Move the complete frontend directory, including bindings, patches, tests and playground. Adjust relative imports between moved and unmoved packages, Vite roots, Wails frontend directory/output, both asset implementations, binding generation paths, Tailwind sources and packaging. Verify the embedded filesystem's served root, not just its build path.
5. **AR01f — Developer tooling.** Move the tools directory and add a private workspace package. Change repository-root calculations from tools/ai's two parent levels to three, and tools/perf's one level to two. Update the path classifier, legacy inventory, i18n checks, validator, usage examples and synthetic test fixtures. Ensure plugin-local frontend and mobile paths still classify correctly.
6. **AR01g–AR01h — Dependency/workspace integration.** Reconcile root and nested Go modules, sum files, package manifests, workspace importers and lockfile. PNPM package globs become pkgs/* and plugins/*/frontend; the existing Paneforge patch moves under pkgs/frontend/patches. Do not hand-edit package versions or discard unrelated lockfile changes.
7. **AR01i–AR01j — Build and generated contracts.** Update Taskfiles, build scripts, CI workflows, development commands and Wails configuration. Regenerate bindings with the pinned Wails version and update consumers of the changed Go import paths. Confirm binding generation is repeatable and has no stale files.
8. **AR01k–AR01l — Cleanup and verification.** Search tracked and untracked source paths for obsolete references, distinguish legitimate plugin-local paths and historical documentation, update active docs and AGENTS.md, and verify all affected builds and tests. Remove obsolete directories only once their consumers are migrated.

## Known coupling at the audit baseline

- Root go.mod requires and replaces sdk/go, and first-party plugins use the separate module.
- pnpm-workspace.yaml explicitly includes frontend and sdk/typescript; patchedDependencies refers to frontend/patches/paneforge@1.0.2.patch.
- wails.yaml refers to desktop/icon.png, frontend directory and frontend/dist; the binding output is relative to the frontend configuration.
- assets_production.go embeds frontend/dist; assets_dev.go uses os.DirFS with the old path. Inspect the filesystem consumers and subdirectory handling.
- host_desktop.go and host_android.go import the root native host packages; Android also imports mobile/bundled.
- Taskfile.yml contains old paths for bindings generation and drift checks, SDK checks, Go test/vet, Android tests, developer tools, cleanup and frontend fingerprints.
- tools/ai/{main,validate,i18n,legacy}.mjs and tools/perf.mjs compute the repository root relative to their current directories. tools/ai/{changes,checks,check.test}.mjs classify paths and build verification commands. Update actual paths and test expectations together.
- AGENTS.md, .agents/skills, README and active architecture, package, development, CI, extension and mobile documentation need a consistent source-layout update.

## Acceptance and delivery

Work only on dev, integrate parallel changes before editing and before each push. Prefer coherent, individually buildable commits. Do not force-push or ship an intermediate broken layout. Run the existing focused Go SDK, plugin, frontend, package and tooling tests; go test/vet for root and services, frozen PNPM install, Svelte/TypeScript checks, frontend/plugin builds, binding drift check, and Linux and Android CI-equivalent tasks discovered in Taskfile.yml. On Linux verify desktop startup, icons and plugin discovery; Android build and device checks may be explicitly marked pending if the required environment is absent. Record exact commands, results, blockers and commit IDs. No schema, user data or API behavior changes are in scope.

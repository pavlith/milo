# IDE Foundation modernization

The package is named `@pavlith/ide`. Its source directory remains `pkgs/lego` during migration.

## IDE01–IDE02

- Align package documentation with the manifest.
- Dispose Quick Access registrations rather than registering on teardown.
- Centralize cleanup of runtime registrations for declarative and imperative hosts.
- Return all workspace search matches, including zero-width regex matches; support standard regex substitutions when preserve-case is disabled.
- Add regression tests for these changes.

## Deferred

- Regenerate the workspace pnpm lockfile with the actual toolchain before deleting the standalone npm lockfile. Do not hand-edit dependency resolutions.
- Review upstream Molecule, VS Code, and imported theme/icon notices before publishing; the current package LICENSE is incomplete.
- Preserve the existing public API until the IDE03 runtime migration.
- Keep shared UI, theme, layout, and Monaco integration changes separate; no new dependencies in this step.

## Verification

From this package, using the existing standalone npm lockfile:

```sh
npm ci
npm run check
npm test
npm run build
```

The root pnpm workspace integration needs a regenerated lockfile before it can be considered verified.

## IDE03a — runtime and lifetime

- Introduce canonical `createWorkbench`, `WorkbenchRuntime`, `WorkbenchAPI`, `useWorkbench` and `provideWorkbench`.
- Expose an instance-owned cancellation signal and cleanup registration.
- Use per-extension scopes for rollback and unload; existing synchronous activation is preserved.
- Migrate demo, provider, workbench, localization and command UI to canonical APIs.
- Keep deprecated aliases only as migration scaffolding; remove them after consumer audit, along with redundant controller and global event layers.

## IDE03b — feature-owned operations

- Move Explorer actions, editor actions, panel controls, search operations and built-in extension initialization out of controllers.
- Keep deprecated controller access lazy and delegate to the feature runtime during migration.
- Close instance event and dialog channels on lifetime disposal; late registrations cannot reopen them.
- Reject replace-all confirmation when the query or options change while the dialog is open.

## IDE03e — editor and diagnostics state

- Extract editor groups, focus, split/clone/move/detach and navigation target into EditorState without a Monaco dependency.
- Extract model and contributed diagnostics into DiagnosticsState, including path remapping and disposal.
- Keep WorkbenchState as the composition root and preserve existing accessors during migration.
- Reject detached groups during tab operations, preserve dirty documents when another view opens during confirmation, and recheck workspace mutation state before discarding.

## IDE03f–IDE03g — public API cleanup

- Remove controller adapters, global EventBus/decorators, observable wrappers, the old Molecule entry point and deprecated runtime aliases.
- Remove legacy model and service barrels; use canonical feature contracts instead. Preserve VS Code-style theme conversion via the explicit ThemeSource type.
- Keep source asset attribution and existing browser workspace storage keys; these are not runtime compatibility layers.
- No dependency changes. Local build/typecheck/tests remain required before release.

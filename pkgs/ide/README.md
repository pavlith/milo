# @pavlith/ide

Svelte 5 IDE shell and host-neutral editor/contribution runtime. Requires a
Svelte-aware ESM bundler; Monaco and its workers load on first text editor use.

```svelte
<script lang="ts">
    import { Workbench, WorkbenchState } from '@pavlith/ide';
    import '@pavlith/ide/style.css';
    const bench = new WorkbenchState({ name: 'Workspace', files: [] });
</script>
<Workbench {bench} />
```

Give the shell a parent with a defined height. Compile the stylesheet with
Tailwind CSS 4 (for Vite, `@tailwindcss/vite`). The stylesheet includes shared
UI, theme tokens and source discovery. Published ESM includes TypeScript
declarations and Svelte components; application entrypoints and native bindings
are excluded.

An empty configuration uses isolated memory preferences. For a durable browser
host, pass `browserWorkspace(window.localStorage, 'my-workspace')` to
`createWorkbench`, then call `render(element)` and await `dispose()` at teardown.
The default storage namespace preserves existing demo data. Hosts can supply
`Workspace.preferences`, save/change callbacks, layoutStorage and themeStorage
instead; failures propagate without replacing the in-memory saved baseline.
Milo supplies its own trusted storage, native window and plugin adapters through
the same runtime contracts. Never pass native capabilities to untrusted plugins.

PaneForge 1.0.2 requires the distributed keyboard-collapse/size-restoration patch.
For pnpm consumers, copy `patches/paneforge@1.0.2.patch` from the installed
`@milo-platform/ui` package to `patches/paneforge.patch` and add to `pnpm-workspace.yaml`:

```yaml
patchedDependencies:
  paneforge@1.0.2: patches/paneforge.patch
```

Reinstall to apply it. Other package managers can apply the same patch through
their dependency patch mechanism. No postinstall script modifies dependencies.
The isolated package acceptance test applies this shipped patch, checks the
published declarations, builds and opens the complete shell outside the workspace.
See LICENSE and NOTICE for distribution and asset attribution.


For contribution-based applications, import canonical components from
`@pavlith/ide/shell` and create an independent graph with
`createWorkbenchRuntime` from `@pavlith/ide/runtime`. Provide actions and
WorkbenchPresentation (translation, preferences and an instance root). Compose
WorkbenchShell with Header, activity/status snippets and ContributionLayout.
File-oriented Workbench uses the shared shell, sidebar parts and layout renderer
with file-specific adapters. Both hosts render activities, views, panels and
status items registered directly on their runtime contribution registry. Native controls,
services, editor registrations and permissions remain host responsibilities.
`@pavlith/ide/layout/runtime` exports LayoutRuntime, LayoutMode and LayoutPreset.

`@pavlith/ide/appearance` exports AppearanceRuntime, AppearanceLifecycle and
AppearanceSettings. Hosts supply persistence and confirmation adapters; imported
themes retain strict data-only validation. Each instance owns preferences, theme
registrations, subscriptions and portals. Dispose the runtime and appearance owner
on unmount. Monaco's actual editor theme remains page-global: the most recently
focused participating Workbench controls it, as documented in the theme policy.

Distribute the companion set together: `@milo-platform/theme`, `ui`, `data-contract`,
`view` and `@pavlith/ide`. `pnpm pack` resolves their workspace/catalog dependencies
to package versions. The existing external acceptance builds and installs these
tarballs with local overrides, without workspace aliases or native bindings:

```sh
IDE_ARTIFACTS="$PWD/bin/ide-packages" task ide:test:package
```

The directory contains the same five tarballs used by acceptance. Publish the
companion versions together or install the tarballs with package-manager overrides.
No npm publication or public release is performed by this task. Keep the supplied
PaneForge patch until an equivalent upstream fix passes the existing regressions.

---
name: milo-plugin
description: Use for plugin SDKs, package manifests, activation and deactivation, contribution permissions, or independent plugin build and packaging.
---

# Milo plugins

Use the versioned contracts for package compatibility and IPC. [Plugin SDK and host](../../../docs/PLUGINS.md)

- Backend authors use the independent [Go SDK](../../../sdk/go/) and UI authors use the [TypeScript SDK](../../../sdk/typescript/). Keep plugins independently buildable. Follow the module replacement and root pnpm workspace dependency pattern in the [Hello World example](../../../examples/hello-world/README.md) for this checkout.
- For host changes, trace install, activation, rollback and deactivation through [the plugin host](../../../services/plugins/). Preserve package API version checks, owner-scoped permissions and contribution disposal. Keep the API v1 lifecycle wire names stable. Declare capabilities and file sources in the manifest, and keep integration handlers and payload semantics in the provider. See the migration instructions when replacing retired first-party packages. Refer to the contract for supported contributions and capabilities.
- Reuse the example's manifest, Go entry point and isolated frontend as the packaging reference. The example and first-party packages include [the shared build tasks](../../../build/plugins/Taskfile.yml). Use `task --dir examples/hello-world package` when verifying packaging, or `task ci:hello-world` to produce the Linux archive. Follow the example README for an install and lifecycle smoke test when behavior requires it.
- Use `task ai:check` for SDK and consumer checks. For SDK changes, run `task sdk:check` and `task sdk:test` alongside verification of the affected Hello World and host consumers. For lifecycle changes, include the [host tests](../../../services/plugins/plugins_test.go) and relevant Workbench tests.
- Keep translation dictionaries in the plugin and declare metadata keys in its manifest. Use the TypeScript SDK locale subscription for isolated surfaces. Bundle first-party English and Russian dictionaries on Linux. Android development is frozen. [Localization contract](../../../docs/PLUGINS.md#localizing-a-plugin)

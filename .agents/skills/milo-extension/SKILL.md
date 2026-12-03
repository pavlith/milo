---
name: milo-extension
description: Use for extension SDKs, package manifests, activation and deactivation, contribution permissions, or independent extension build and packaging.
---

# Milo extensions

Use the versioned contracts for package compatibility and IPC. [Extension SDK and host](../../../docs/EXTENSIONS.md)

- Backend authors use the independent [Go SDK](../../../sdk/go/) and UI authors use the [TypeScript SDK](../../../sdk/typescript/). Keep extensions independently buildable. Follow the module replacement and frontend link pattern in the [Hello World example](../../../extensions/examples/hello-world/README.md) for this checkout.
- For host changes, trace install, activation, rollback and deactivation through [the extension host](../../../modules/extensions/). Preserve package API version checks, owner-scoped permissions and contribution disposal. Keep the subprocess protocol and isolated UI bridge compatible with existing packages. Refer to the contract for supported contributions and capabilities.
- Reuse the example's manifest, Go entry point and isolated frontend as the packaging reference. Use `task --dir extensions/examples/hello-world package` when verifying packaging, or `task ci:hello-world` to produce the Linux archive. Follow the example README for an install and lifecycle smoke test when behavior requires it.
- Use `task ai:check` for SDK and consumer checks. For SDK changes, run `task sdk:check` and `task sdk:test` alongside verification of the affected Hello World and host consumers. For lifecycle changes, include the [host tests](../../../modules/extensions/extensions_test.go) and relevant Workbench tests.
- Keep translation dictionaries in the extension and declare metadata keys in its manifest. Use the TypeScript SDK locale subscription for isolated surfaces. Bundle first-party English and Russian dictionaries on Linux and Android. [Localization contract](../../../docs/EXTENSIONS.md#localizing-an-extension)

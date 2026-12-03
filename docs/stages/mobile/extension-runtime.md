# M07 — Mobile Extension Runtime

Linux loads locally installed packages and runs each declared Go backend in a supervised subprocess. Android loads the explicit bundle list in the Android host. Each Android extension's Go handler is compiled into the application and its Svelte surfaces are part of the Workbench build.

Both execution paths use the API v1 manifest types, SDK handler and client, activation identity, declared permissions, and native Action and Search catalogs. The host gives each activation its own module scope. A failed initialization, contribution registration or activation rolls back owned registrations. Deactivation first asks EditorManager to close the contributed resources, then removes UI contributions, cancels actions, searches and task runs, and stops the handler. Old session tokens cannot affect a later activation. Logs, notifications, completed task records and private extension data retain their existing lifetimes.

Android starts with bundles inactive after a process restart. A replacement Activity reconnects to the running Go process, obtains the current activation tokens and remounts contributions. Each bundle can use its own directory below `files/milo/data/extensions/data/<id>`. The bundled handler has the application's trust and must cooperate with cancellation. Its SDK client applies the same capability checks as the subprocess transport.

## Register a bundle

1. Put shared Go business logic in an importable package that returns a fresh SDK `milo.Handler` per activation. The independent Linux entry point can give the same handler to `milo.Serve`.
2. Define an `extensions.Bundle` with an API v1 manifest, description, compatible Android architectures and the handler factory. Keep contribution IDs under the extension ID. Use the existing permission names, actions, editors, header actions and search providers. Bundled manifests leave executable and HTML entrypoints empty.
3. Add the bundle to the explicit `extensions.NewBundled` list in the Android host. If it has UI, add its trusted loaders to the Mobile Workbench's `bundledUI` map and register destinations under the same owner. Header actions target an owned destination or editor. Register UI-owned actions through the same Contribution Registry and use EditorManager for resource sessions.
4. Build the APK. In **Settings → Extensions**, check the bundle's metadata, permission list and status, then activate it. Test action invocation, search and deactivation. Bundled packages are managed by APK distribution.

The first bundled extension is [Hello World](../../../extensions/examples/hello-world/README.md). It shares greeting, search and demo task handlers with the independently packaged Linux example. Android's **Hello World** destination and Search both open the full-screen greeting resource. Sending a greeting writes an Output record and posts an in-app notification. Starting the demo task opens Tasks so it can be cancelled. The app creates no greeting, demo task or demo log on startup.

Android renders trusted build-time components. The pinned Wails Android WebView installs its JavaScript interface for the WebView, so the Android host does not mount external extension iframes. Linux keeps its existing MessagePort UI boundary. [SDK and package contract](../../EXTENSIONS.md)

## Verification

Go regression tests cover registration and platform compatibility, rejected capabilities, activation rollback, stale session tokens, owner-qualified search references, cancellation of action and task work and retention of extension-private data. The mobile navigation regression covers guarded deactivation and removal of the owner's destination, editor and action. The combined build and native evidence is tracked in [M08 verification](native-integration.md#verification).

The remaining native acceptance is consolidated in the [M08 device checklist](native-integration.md#device-acceptance-checklist). The combined baseline passed Linux and Android CI, including Linux subprocess compatibility and Android packaging. Lifecycle regression CI passed on `4ac2062`; physical Android checks are tracked in [Android Core acceptance](android-core.md#device-acceptance). The bundled extension model is intentionally limited to trusted APK content.

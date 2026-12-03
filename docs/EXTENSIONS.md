# Extension SDK and host

Milo supports explicitly trusted local developer packages on Linux amd64 and arm64. Open **Edit → Extensions**, use **Choose Folder** or enter the absolute path to a built package directory, and choose **Install**. Search installed packages by name, ID or version, and filter by lifecycle status. Review the API version, entrypoints, declared permissions and any diagnostics before choosing **Activate**. Installation does not start code, and Milo starts with installed packages disabled on each launch. Native backends run as the current OS user and can access files and the network outside the SDK. Actual OS isolation and public distribution belong to Stage 12.

**Deactivate** first closes the extension's tabs through the Workbench's protected editor close flow. It then removes the activation's contributions, cancels registered operations and stops its subprocess. Failed activation rolls back partial registrations. Use **Retry Activation** to retry a failed package after resolving its diagnostic. Lifecycle operations are serialized per package. An unexpected exit marks the package failed and removes its available contributions. The row menu offers **Uninstall** for an inactive package and asks for confirmation before removing its files. Extension-owned data stays in `$XDG_DATA_HOME/milo-platform/extensions/data/<id>`, with the usual XDG default of `~/.local/share`. Installed versions live under `extensions/packages/<id>/<version>` within the Milo data root. Reinstalling requires uninstalling the previous package first.

On Android, open **Settings → Extensions** for APK-bundled extensions. The screen shows name, version, description, compatible platforms, capabilities, status and activation diagnostics. Activate or deactivate each bundle explicitly. To change the installed bundles, install a different APK. [Android runtime and registration](stages/mobile/extension-runtime.md)

## API version 1 package

A package is an unpacked directory with a UTF-8 `manifest.json` and one or both entrypoints. The host stages a copy on the same filesystem and atomically installs it. It rejects symlinks, special files, traversal, unsupported platforms, invalid API or version values, conflicting IDs, unknown permissions and invalid contribution targets. Package files are limited to 64 MiB total and 512 entries. The manifest is limited to 64 KiB and the frontend HTML to 1 MiB.

```json
{
  "id": "example.hello",
  "name": "Hello World",
  "version": "0.1.0",
  "apiVersion": "1",
  "entrypoints": {
    "backend": { "linux-amd64": "backend/linux-amd64/hello-world" },
    "frontend": "frontend/index.html"
  },
  "permissions": ["action.register", "action.invoke", "search.register", "logger.write", "notify.publish"],
  "contributes": {
    "activities": [{ "id": "example.hello.activity", "title": "Hello World", "icon": "box" }],
    "views": [{
      "id": "example.hello.sidebar",
      "title": "Hello World Sidebar",
      "region": "primary",
      "activity": "example.hello.activity"
    }],
    "editors": [{ "id": "example.hello.editor", "title": "Hello World" }],
    "actions": [{
      "id": "example.hello.open",
      "title": "Open Hello World",
      "editor": "example.hello.editor"
    }]
  }
}
```

All contribution IDs are unique within the manifest and start with the extension ID and a dot. Metadata can include `order` and a host icon name (`box`, `file`, `search`, `terminal`). Activities can own Primary Sidebar views. Secondary Sidebar views omit `activity`. Panels, footer status items and editors use the same HTML entrypoint. The UI SDK identifies the rendered surface by kind and ID. API v1 editor frames hold transient UI state and have no save, restore or dirty-state protocol.

### Opening resource editors

Editors are singletons by default. To open individual resources, declare an editor with `"resource": true` and an owned action with `"editor"` set to that editor ID and `"acceptsArguments": true`. Invoke the action with `bridge.invoke({ id, args: { resource } })` and the `action.invoke` grant. The action requires exactly one nonempty opaque string, up to 512 UTF-8 bytes. The renderer receives it as `surface.resource` on Linux and `tab.resource` in the trusted Android component. The Workbench uses the editor type and resource to focus an existing tab in the current group or open a new one. The extension interprets the reference and checks it against its own data. Keep credentials and message bodies out of resource references.

### Menu contributions

Menus can contribute sections, groups, submenus, items and separators. A child can attach to `milo.workbench.file`, `milo.workbench.edit`, `milo.workbench.view`, `milo.workbench.help` or an eligible earlier item in its own manifest. Menu items and header actions reference an action declared by the same extension. The Workbench may place header actions in its overflow menu to fit the window. An action can open an owned editor with an `editor` reference or be handled in Go. Set `acceptsArguments` for resource editor actions and backend actions that take string arguments. Search providers require a backend. Search results and notification buttons can reference the extension's own actions. [Contribution Registry](WORKBENCH.md#contribution-registry)

## Go SDK and subprocess protocol

Build the backend as a separate executable using [the Go SDK](../sdk/go/). When building against this checkout, use `github.com/pavlith/milo/sdk/go` with a local Go module replacement pointing to `sdk/go`. The SDK uses the standard library. See the [independent Hello World example](../extensions/examples/hello-world/README.md) for a buildable consumer.

The process communicates via UTF-8 JSON-RPC 2.0 over stdin and stdout, with one JSON object per line, positive integer request IDs and a 256 KiB frame limit. Reserve stdout for protocol messages. Stderr is diagnostic output and the host does not ingest it as authorized Logger messages. The host sends `extension/initialize` with its API version, assigned session, package ID, granted permissions and data directory. The backend echoes the API version and session. After Workbench registration, the host sends `extension/activate`. The host dispatches `action/invoke`, `search/query` and `task/run` to SDK handlers. `$/cancelRequest` forwards cancellation to a handler context. Handshake, invocation, query and graceful shutdown have deadlines. On shutdown the host sends `extension/shutdown` and terminates the Linux process group if it remains running.

| Grant | API v1 capability |
| --- | --- |
| `action.register` | Declare actions in the manifest and bind backend handlers or owned editor references. |
| `action.invoke` | Invoke the session's own declared actions. Direct Go calls target backend actions. UI calls can also open a declared editor through the Workbench. |
| `search.register` | Declare search providers and handle bounded queries in the backend. |
| `logger.write` | Publish an owner-labelled message through Milo Logger. |
| `notify.publish` | Publish in-app notifications with optional references to owned actions. |
| `settings.theme` | Read Milo's theme preference. |
| `task.run` | Start a cancellable Go task handled by the extension backend. API v1 reports indeterminate progress. |
| `data.query` | Read structured JSON data from an owned backend handler. UI only; request and response limits are 16 KiB and 64 KiB. |

The host derives ownership from the connection or the Workbench activation and verifies grants and arguments per call. Stable errors include incompatible (`-32001`), permission denied (`-32002`), unavailable (`-32003`), invalid arguments (`-32602`), cancelled (`-32800`) and internal (`-32603`). The Go Action and Search registries remain authoritative for native registrations. The Workbench consumes their existing catalogs and uses the Contribution Registry for UI registrations.

A trusted bundled backend uses the same Go SDK handler and client. The host calls its handlers in-process and applies the same grants, scope and owner validation. The extension's transport-independent Go package can serve both builds. Android-specific build registration and Svelte entrypoints stay in the application composition and Workbench. [Hello World](../extensions/examples/hello-world/README.md)

## Isolated TypeScript UI on Linux

Bundle HTML, JavaScript and CSS into one frontend HTML document. Resources can be inlined, with data URLs for images and fonts. Milo renders the document in an iframe with `sandbox="allow-scripts"` and an opaque origin. The document's CSP permits inline scripts and styles and blocks network fetches, external script loads, forms and nested frames. The iframe has no host DOM access. The pinned Wails Linux guard blocks reserved native messages from child frames.

Use [the TypeScript SDK](../sdk/typescript/) to connect once for each rendered surface. Milo accepts a transferred MessagePort only from the expected frame, with an opaque origin and the per-document nonce. It then sends the surface kind, ID and current light or dark theme on that port. The bridge accepts bounded, validated requests for logging, notifications, theme preference and owned action invocation. The extension never receives the privileged Wails bindings or backend session token. The channel closes when the surface unmounts or navigates. External UI packages are local and trusted even with the DOM and bridge boundaries in place.

## Future extensions

Marketplace distribution, archive packaging, remote installs, automatic updates, and OS-level sandboxing are later work. Mail uses opaque resource references and owns its data and protocol logic. Contacts and Calendar also remain separate extensions.

### Owner-scoped data queries

A package with a backend may opt into `data.query`. UI calls use `bridge.query<T>(id, input)` with a JSON object and an operation ID starting with the extension ID and a dot. The host checks the active session, permission, owner prefix and request size; only registered SDK `Handler.Data` handlers can respond. The same contract applies to Linux JSON-RPC (`data/query`) and trusted bundled calls. A query is read-only by convention (trusted backend code enforces domain semantics). Responses are limited to 64 KiB of JSON and errors are sanitized by the host. Calls have the Workbench deadline and are cancelled on session teardown. Large messages need a paginated or chunked operation rather than a larger wire frame. The existing API version stays at 1; older hosts do not implement this optional grant.

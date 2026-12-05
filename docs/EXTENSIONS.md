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

Build the backend as a separate executable using [the Go SDK](../sdk/go/). When building against this checkout, use `github.com/pavlith/milo/sdk/go` with a local Go module replacement pointing to `sdk/go`. The Go SDK uses the standard library. In this repository the root pnpm workspace supplies the TypeScript SDK via `workspace:*`; use the single root lockfile and `task deps` for pinned dependencies. See the [independent Hello World example](../examples/hello-world/README.md) for a buildable consumer.

The optional Go SDK package `local` binds a private store to owned action, query and search handlers on both transports. Extensions supply their SQLite driver. `OpenSQLite` enables WAL and runs versioned migrations. `OpenSQLiteDatabase` preserves the database's journal mode and lets the extension run `MigrateSQLite` or its own upgrade path. Both open a private database in the assigned data directory with foreign keys enabled. Contacts, Drive and My Tasks use the shared handler; Mail keeps its credential and sync lifecycle and shares the database initialization and action payload decoder.

The process communicates via UTF-8 JSON-RPC 2.0 over stdin and stdout, with one JSON object per line, positive integer request IDs and a 256 KiB frame limit. Reserve stdout for protocol messages. Stderr is diagnostic output and the host does not ingest it as authorized Logger messages. The host sends `extension/initialize` with its API version, assigned session, package ID, granted permissions and data directory. The backend echoes the API version and session. After registering the native catalogs, the host sends `extension/activate`. Desktop and Android Workbench surfaces are published only after the backend commit succeeds; if UI registration then fails, the host rejects and tears down the activation. The host dispatches `action/invoke`, `search/query` and `task/run` to SDK handlers. `$/cancelRequest` forwards cancellation to a handler context. Handshake, invocation, query and graceful shutdown have deadlines. On shutdown the host sends `extension/shutdown` and terminates the Linux process group if it remains running.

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

A trusted bundled backend uses the same Go SDK handler and client. The host calls its handlers in-process and applies the same grants, scope and owner validation. The extension's transport-independent Go package can serve both builds. Android-specific build registration and Svelte entrypoints stay in the application composition and Workbench. [Hello World](../examples/hello-world/README.md)

## Isolated TypeScript UI on Linux

Bundle HTML, JavaScript and CSS into one frontend HTML document. Resources can be inlined, with data URLs for images and fonts. Milo renders the document in an iframe with `sandbox="allow-scripts allow-forms"` and an opaque origin. The document's CSP permits inline scripts and styles and blocks network fetches, external script loads, form navigation and nested frames. Form submit handlers run inside the isolated document. The iframe has no host DOM access. The pinned Wails Linux guard blocks reserved native messages from child frames.

Use [the TypeScript SDK](../sdk/typescript/) to connect once for each rendered surface. Milo accepts a transferred MessagePort only from the expected frame, with an opaque origin and the per-document nonce. It then sends the surface kind, ID and current theme and locale on that port. The bridge accepts bounded, validated requests for logging, notifications, theme preference and owned action invocation. The extension never receives the privileged Wails bindings or backend session token. The channel closes when the surface unmounts or navigates. A successful frontend document is cached for the current activation only. Failed reads are not retained; use the surface’s Retry action to load a fresh frame without reinstalling or deleting extension data. The Workbench console reports the contribution ID, owner, surface kind and failure phase without recording tokens or bridge payloads. External UI packages are local and trusted even with the DOM and bridge boundaries in place.

## Future extensions

Marketplace distribution, archive packaging, remote installs, automatic updates, and OS-level sandboxing are later work. Mail uses opaque resource references and owns its data and protocol logic. Contacts and Calendar also remain separate extensions.

### Owner-scoped data queries

A package with a backend may opt into `data.query`. UI calls use `bridge.query<T>(id, input, signal?)` with a JSON object and an operation ID starting with the extension ID and a dot. The host checks the active session, permission, owner prefix and request size; only registered SDK `Handler.Data` handlers can respond. The same contract applies to Linux JSON-RPC (`data/query`) and trusted bundled calls. A query is read-only by convention (trusted backend code enforces domain semantics). Responses are limited to 64 KiB of JSON and errors are sanitized by the host. Calls have the Workbench deadline and are cancelled on session teardown. An optional abort signal cancels the caller's wait and asks supported hosts to cancel the backend request. Large messages need a paginated or chunked operation rather than a larger wire frame. The existing API version stays at 1; older hosts do not implement this optional grant.

The `@milo-platform/extension-ui/workspace` entrypoint provides `OwnedTransport` and `ownedClient` for extension views shared by desktop and trusted Android bundles. `ownedClient` prefixes operation IDs, sends bounded JSON action arguments and reports rejected actions as `BridgeError`. The host authorizes each operation against the active session and the package's declared capabilities.

### Drive export

The first-party Drive manifest grants `drive.export`. The desktop Workbench accepts export requests only for the authenticated Drive resource editor and its own file. The native host opens a destination chooser and streams the selected version to a temporary file before replacing the chosen destination. No destination path is passed to the extension frame. Android uses its available save and share capabilities. [Drive behavior](stages/extensions/drive-tasks.md#drive)

### Mail and Contacts

The optional API v1 `bridge.contactMail` exposes recipient lookup, sender add/open and draft composition. The trusted Android adapter uses the same host call. The host requires active UI sessions for both first-party plugins and validates the directional `integration.contacts` and `integration.mail` manifest grants. Requests are limited to the defined operations. Recipient lookup returns up to sixteen IDs, display names and email addresses. Contacts can request a Mail draft with one validated email address. Opening tabs uses host-resolved owner-scoped editor actions. Mail uses the SDK recipient projection for autocomplete and multiple selection. A future consumer can reuse this projection through a capability granted by the host. Session tokens stay inside the Workbench. [Contacts lifecycle and UI](stages/extensions/contact.md)

## Localizing an extension

Milo supplies the active locale, `en` or `ru`. Each extension owns its dictionaries. First-party extensions ship both languages. A third-party extension can ship only English, and a missing Russian key falls back to English.

1. Create `locale/en.json` and optionally `locale/ru.json`. Use matching keys and positional placeholders in both files.

   ```json
   {
       "name": "Hello World",
       "open": "Open Hello World",
       "greeting": "Hello, {0}!"
   }
   ```

2. Add `localization` to an API v1 manifest. Reference dictionary keys with `nameKey`, `descriptionKey`, or a contribution's `titleKey` or `descriptionKey`. Keep the existing English text fields. IDs still identify contributions and editor resources.

   ```json
   {
       "id": "example.hello",
       "name": "Hello World",
       "nameKey": "name",
       "version": "0.1.0",
       "apiVersion": "1",
       "entrypoints": { "frontend": "frontend/index.html" },
       "localization": { "en": "locale/en.json", "ru": "locale/ru.json" },
       "permissions": ["action.register"],
       "contributes": {
           "editors": [{ "id": "example.hello.editor", "title": "Hello World", "titleKey": "name" }],
           "actions": [{
               "id": "example.hello.open",
               "title": "Open Hello World",
               "titleKey": "open",
               "editor": "example.hello.editor"
           }]
       }
   }
   ```

3. Import the dictionaries into the isolated frontend bundle. Read the initial value from `bridge.surface.locale` or subscribe with `bridge.onLocale`, which immediately delivers the current value and then delivers changes. Existing `onAppearance` listeners also receive `locale`. The bridge keeps the same surface and resource during a language change.

   ```ts
   import { connect, createTranslator } from "@milo-platform/extension-ui";
   import en from "../locale/en.json";
   import ru from "../locale/ru.json";

   const translate = createTranslator(en, ru);
   const bridge = await connect();
   const unsubscribe = bridge.onLocale((locale) => {
       document.documentElement.lang = locale;
       document.querySelector("h1")!.textContent = translate(locale)("greeting", "Milo");
   });
   // On unmount:
   // unsubscribe();
   // bridge.close();
   ```

4. Include the manifest, dictionaries and isolated HTML in the Linux package. The frontend imports its translations at build time. The host reads dictionary files only for package metadata and backend message references. Each declared dictionary is a UTF-8 JSON object with unique string keys and nonempty string values, up to 64 KiB, under a relative package path. The usual package containment and size limits apply. Validate first-party sources with `task i18n:check` or run `node tools/ai/i18n.mjs --package DIRECTORY` against a developer package.

5. For a trusted APK bundle, embed the same manifest and dictionaries in the Go extension package and pass them through `plugins.Bundle`. Register the trusted renderer as usual and read the shared `locale` store from its mobile Workbench context. The first-party bottom-navigation destinations use the localized extension name. See the [Hello World example](../examples/hello-world/README.md).

The Go SDK also accepts `protocol.MessageRef{Key: "greeting", Args: []string{"Milo"}}` in the optional `TitleMessage` and `DescriptionMessage` fields of notifications and search results. Tasks support `TitleMessage`. Keep the literal fields for consumers that use them. Third-party packages using legacy fields alone continue to work. Milo resolves references within the calling package and preserves the parameter values, including user-entered names. Technical errors and log messages retain their existing contract.

### Consistent settings layout

The optional shared stylesheet `sdk/typescript/settings.css` provides semantic, responsive settings content, group, heading, row, copy, action and select classes. Bundle it into the extension frontend; do not rely on host DOM or stylesheet inheritance. Use the existing color tokens, extension-owned translations and platform-appropriate controls. Keep the page title in the host, organize extension content into groups, and retain touch-sized controls in bundled Android settings. The Mail extension demonstrates the shared layout. Active desktop extensions with registered settings pages expose shortcuts in Settings → Extensions.

### Primary Sidebar refresh

A desktop primary view can opt into the host header refresh button with `bridge.onRefresh(listener)`. Register the listener when the view mounts and call the returned unsubscribe during teardown. The Workbench shows the button only while a listener is registered on the authenticated view port. Refresh should reload local view data without resetting navigation or recreating the frame. It is not a request to synchronize remote data. Other surfaces and older packages remain compatible; they do not gain a refresh button automatically. Primary Sidebar visibility remains controlled by the activity bar and Workbench layout actions.

### Resource editor titles

A desktop resource editor can call `bridge.setResourceTitle({ en: "Inbox", ru: "Входящие" })` after loading its resource. The host accepts only bounded plain-text EN/RU labels (up to 160 UTF-16 code units each), from the authenticated frame for that exact tab. The contribution title is the initial fallback. Resource identity, owner, editor type, pinning and group membership are unchanged. Locale changes update titles even for inactive tabs. Custom user labels can be supplied as `{ en: label }`; they are not Core translation keys. Legacy packages continue using their manifest title. This optional desktop UI capability does not modify the backend action protocol.

The optional second argument to `bridge.setResourceTitle(title, icon)` changes the same tab’s icon using the host icon vocabulary (`box`, `mail`, `file`, `search`, `terminal`, `tasks`, `trash`, `inbox`, `sent`, `folder`). Unknown icon names are rejected. Omitting the icon preserves the current icon. Arbitrary SVG, HTML and image URLs are not accepted. Mail uses its shared folder-role mapping for the sidebar and resource tabs. This runtime vocabulary does not change manifest validation.

### Portable UI primitives

Extensions can use Button, SearchInput, Segmented and Avatar through `@milo-platform/extension-ui/ui/*`. Import `@milo-platform/extension-ui/ui/styles.css` into the bundle. It includes theme defaults, and `@milo-platform/theme/extension.css` provides the full isolated document base. Labels come from the extension. Give icon-only buttons accessible names and localized hints.

The existing `onAppearance` listener reports the resolved light or dark theme, locale, allowlisted colors and optional `density`. Supported values are `compact`, `comfortable` and `touch`. The shared SDK Surface applies the allowlisted colors and density to the extension document and defaults to compact with older API v1 hosts. [Appearance and density](DESIGN_SYSTEM.md#extension-compatibility)


### Dirty resource editors

A resource editor can report `bridge.setResourceDirty(true)` while it has
unsaved changes, then report false only after durable save acknowledgement.
The authenticated frame can affect only its own resource tab; no arbitrary
tab identifier is accepted. Desktop Workbench retains dirty editor renderers
within the same editor group while another tab is focused and uses its
existing close confirmation. This API does not expose a remote Save/Discard
handler; the extension must save its own content and report success.
It does not guarantee persistence on process termination or renderer relocation.
